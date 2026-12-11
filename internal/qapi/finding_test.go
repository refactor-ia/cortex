package qapi

import (
	"strings"
	"testing"

	"github.com/refactor-ia/cortex/internal/qarole"
)

// findingFixture builds one framed role result: the frame identity facts a
// resolved route and the installed asset digests carry, plus the report text a
// role returned.
func findingFixture(t *testing.T, role qarole.RoleID, report string) Finding {
	t.Helper()
	return Finding{
		Route:       resolvedRoute(t, role),
		ActorSHA256: strings.Repeat("a", 64),
		SkillSHA256: strings.Repeat("b", 64),
		Report:      report,
	}
}

// findingPart is one part of a finding that its identity and its exact
// deduplication must distinguish.
type findingPart struct {
	name   string
	mutate func(*Finding)
}

// findingParts names every part of a framed role result: the route the frame
// recorded, the installed assets the identity block names, and the report text.
func findingParts(t *testing.T) []findingPart {
	t.Helper()
	return []findingPart{
		{"role", func(finding *Finding) { finding.Route = resolvedRoute(t, qarole.TestDesigner) }},
		{"provider", func(finding *Finding) { finding.Route.Provider = "other-provider" }},
		{"model", func(finding *Finding) { finding.Route.Model = "other-model" }},
		{"effort", func(finding *Finding) { finding.Route.Effort = "low" }},
		{"profile", func(finding *Finding) { finding.Route.ProfileID = "other-profile" }},
		{"override fields", func(finding *Finding) { finding.Route.OverrideFields = []string{"provider"} }},
		{"actor", func(finding *Finding) { finding.ActorSHA256 = strings.Repeat("c", 64) }},
		{"skill", func(finding *Finding) { finding.SkillSHA256 = strings.Repeat("d", 64) }},
		{"report", func(finding *Finding) { finding.Report += " " }},
	}
}

// TestFindingIdentityIsDeterministic pins the identity of one finding that came
// from a framed result: it is one bounded token, the same framed result always
// derives the same token, every part of the finding is framed into it, and a
// finding the frame could not have produced has no identity at all.
func TestFindingIdentityIsDeterministic(t *testing.T) {
	const report = "Requirement R1 leaves the retry policy ambiguous."
	finding := findingFixture(t, qarole.RequirementsAnalyst, report)

	first, err := finding.Identity()
	if err != nil {
		t.Fatal(err)
	}
	second, err := finding.Identity()
	if err != nil {
		t.Fatal(err)
	}
	if first != second {
		t.Fatalf("identity = %q then %q; want one deterministic identity", first, second)
	}
	if suffix := strings.TrimPrefix(first, "finding."); suffix == first || !lowerSHA256(suffix) {
		t.Fatalf("identity %q is not a bounded finding identity", first)
	}

	for _, part := range findingParts(t) {
		t.Run(part.name+" is framed", func(t *testing.T) {
			other := findingFixture(t, qarole.RequirementsAnalyst, report)
			part.mutate(&other)
			identity, err := other.Identity()
			if err != nil {
				t.Fatal(err)
			}
			if identity == first {
				t.Fatalf("identity ignores the %s part: %q", part.name, identity)
			}
		})
	}

	for _, rejection := range []struct {
		name   string
		mutate func(*Finding)
	}{
		{"unsupported role has no identity", func(finding *Finding) { finding.Route.Role = "security-specialist" }},
		{"blank report has no identity", func(finding *Finding) { finding.Report = " \n\t" }},
	} {
		t.Run(rejection.name, func(t *testing.T) {
			rejected := findingFixture(t, qarole.RequirementsAnalyst, report)
			rejection.mutate(&rejected)
			if identity, err := rejected.Identity(); err == nil || identity != "" {
				t.Fatalf("Identity() = %q, %v; want a closed rejection", identity, err)
			}
		})
	}
}

// TestAggregateFindingsRemovesOnlyIdenticalFindings pins exact deduplication:
// an exactly repeated framed result collapses, and a finding that differs in
// any single part survives next to it.
func TestAggregateFindingsRemovesOnlyIdenticalFindings(t *testing.T) {
	const report = "Requirement R1 leaves the retry policy ambiguous."
	base := findingFixture(t, qarole.RequirementsAnalyst, report)

	t.Run("an exact repeat collapses", func(t *testing.T) {
		duplicate := findingFixture(t, qarole.RequirementsAnalyst, report)
		aggregated, err := AggregateFindings([]Finding{base, duplicate, duplicate})
		if err != nil {
			t.Fatal(err)
		}
		if len(aggregated) != 1 {
			t.Fatalf("aggregated %d findings, want 1: %v", len(aggregated), identityList(t, aggregated))
		}
		if aggregated[0].Report != report || aggregated[0].Route.Role != base.Route.Role {
			t.Fatalf("aggregated finding = %#v, want the base finding", aggregated[0])
		}
	})

	for _, part := range findingParts(t) {
		t.Run(part.name+" differs and survives", func(t *testing.T) {
			other := findingFixture(t, qarole.RequirementsAnalyst, report)
			part.mutate(&other)
			aggregated, err := AggregateFindings([]Finding{base, other})
			if err != nil {
				t.Fatal(err)
			}
			if len(aggregated) != 2 {
				t.Fatalf("aggregated %d findings after a %s change, want 2: %v", len(aggregated), part.name, identityList(t, aggregated))
			}
			first, err := base.Identity()
			if err != nil {
				t.Fatal(err)
			}
			second, err := other.Identity()
			if err != nil {
				t.Fatal(err)
			}
			identities := identityList(t, aggregated)
			if identities[0] != first && identities[0] != second {
				t.Fatalf("aggregated identity %q is neither input identity", identities[0])
			}
			if identities[1] != first && identities[1] != second {
				t.Fatalf("aggregated identity %q is neither input identity", identities[1])
			}
		})
	}
}

// TestAggregateFindingsPreservesAMinorityFinding pins minority preservation:
// two roles that agree and one role that disagrees yield both results. Nothing
// is outvoted, merged or dropped, so the single disagreeing role stays visible.
func TestAggregateFindingsPreservesAMinorityFinding(t *testing.T) {
	const agreement = "The retry policy is consistent across the supplied requirements."
	const minority = "Boundary: the retry policy contradicts itself under cancellation."
	minorityFinding := findingFixture(t, qarole.AdversarialTester, minority)

	aggregated, err := AggregateFindings([]Finding{
		findingFixture(t, qarole.RequirementsAnalyst, agreement),
		findingFixture(t, qarole.TestDesigner, agreement),
		minorityFinding,
	})
	if err != nil {
		t.Fatal(err)
	}
	want, err := minorityFinding.Identity()
	if err != nil {
		t.Fatal(err)
	}
	preserved := false
	for _, finding := range aggregated {
		identity, err := finding.Identity()
		if err != nil {
			t.Fatal(err)
		}
		if identity == want {
			preserved = finding.Report == minority && finding.Route.Role == qarole.AdversarialTester
		}
	}
	if !preserved {
		t.Fatalf("the minority finding was not preserved: %v", identityList(t, aggregated))
	}
	agreeing := 0
	for _, finding := range aggregated {
		if finding.Report == agreement {
			agreeing++
		}
	}
	if len(aggregated) != 3 || agreeing != 2 {
		t.Fatalf("aggregated %d findings with %d agreement reports, want 3 and 2: %v", len(aggregated), agreeing, identityList(t, aggregated))
	}
}

// TestAggregateFindingsIgnoresInputOrder pins determinism: the aggregated
// result is the same whatever order the role results arrived in, and an exact
// repeat collapses in every order.
func TestAggregateFindingsIgnoresInputOrder(t *testing.T) {
	const agreement = "The retry policy is consistent across the supplied requirements."
	const minority = "Boundary: the retry policy contradicts itself under cancellation."
	results := []Finding{
		findingFixture(t, qarole.RequirementsAnalyst, agreement),
		findingFixture(t, qarole.TestDesigner, agreement),
		findingFixture(t, qarole.AdversarialTester, minority),
		findingFixture(t, qarole.ExploratoryTester, minority),
	}
	baseline := aggregateKeys(t, results)
	if len(baseline) != len(results) {
		t.Fatalf("aggregated %d findings, want %d: %v", len(baseline), len(results), baseline)
	}
	for name, order := range map[string][]int{
		"reversed":        {3, 2, 1, 0},
		"rotated":         {1, 2, 3, 0},
		"repeat inserted": {2, 0, 3, 1, 0},
	} {
		t.Run(name, func(t *testing.T) {
			permuted := make([]Finding, 0, len(order))
			for _, index := range order {
				permuted = append(permuted, results[index])
			}
			if got := aggregateKeys(t, permuted); strings.Join(got, "\n") != strings.Join(baseline, "\n") {
				t.Fatalf("aggregated result depends on input order:\n got %v\nwant %v", got, baseline)
			}
		})
	}
}

// TestAggregateFindingsIsExactToTheFrameAndTheBytes triangulates the two
// boundaries exact deduplication has: the frame's own delivery and the report
// bytes as they came back, neither of which is normalized.
func TestAggregateFindingsIsExactToTheFrameAndTheBytes(t *testing.T) {
	t.Run("the same facts delivered by another frame stay distinct", func(t *testing.T) {
		const report = "Requirement R1 leaves the retry policy ambiguous."
		pi := findingFixture(t, qarole.RequirementsAnalyst, report)
		route, failure := fixtureResolve(qarole.RequirementsAnalyst, "claude")
		if failure.Code != "" {
			t.Fatalf("qaroute.Resolve(claude) failed: %s", failure.Code)
		}
		inline := Finding{Route: route, ActorSHA256: pi.ActorSHA256, SkillSHA256: pi.SkillSHA256, Report: report}
		aggregated, err := AggregateFindings([]Finding{pi, inline})
		if err != nil {
			t.Fatal(err)
		}
		if len(aggregated) != 2 {
			t.Fatalf("aggregated %d findings, want 2: %v", len(aggregated), identityList(t, aggregated))
		}
	})

	t.Run("composed and decomposed report text stay distinct", func(t *testing.T) {
		composed := findingFixture(t, qarole.RequirementsAnalyst, "Review caf\u00e9 coverage.")
		decomposed := findingFixture(t, qarole.RequirementsAnalyst, "Review cafe\u0301 coverage.")
		if composed.Report == decomposed.Report {
			t.Fatal("fixture reports are not distinct byte sequences")
		}
		aggregated, err := AggregateFindings([]Finding{composed, decomposed})
		if err != nil {
			t.Fatal(err)
		}
		if len(aggregated) != 2 {
			t.Fatalf("aggregated %d findings, want 2: %v", len(aggregated), identityList(t, aggregated))
		}
	})
}

// identityList renders one aggregated result as its finding identities.
func identityList(t *testing.T, findings []Finding) []string {
	t.Helper()
	identities := make([]string, len(findings))
	for index, finding := range findings {
		identity, err := finding.Identity()
		if err != nil {
			t.Fatal(err)
		}
		identities[index] = identity
	}
	return identities
}

// aggregateKeys aggregates one result set and renders every finding as role,
// identity and report, so a test compares the whole aggregated result.
func aggregateKeys(t *testing.T, results []Finding) []string {
	t.Helper()
	aggregated, err := AggregateFindings(results)
	if err != nil {
		t.Fatal(err)
	}
	keys := make([]string, len(aggregated))
	for index, finding := range aggregated {
		identity, err := finding.Identity()
		if err != nil {
			t.Fatal(err)
		}
		keys[index] = string(finding.Route.Role) + "|" + identity + "|" + finding.Report
	}
	return keys
}
