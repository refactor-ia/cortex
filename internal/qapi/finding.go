package qapi

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"unicode/utf8"

	"github.com/refactor-ia/cortex/internal/qarole"
	"github.com/refactor-ia/cortex/internal/qaroute"
)

// Finding is one QA role result: the report text a role returned, attributed to
// the identity facts of the frame that produced it.
//
// A finding is one framed result, not a part of one. A report is bounded plain
// text (see runLocalReport), so the whole result is the only exact and bounded
// unit to identify, deduplicate and preserve. The route is carried because the
// frame's identity block records it: the same report from the same role on
// another provider, model, effort or profile was produced from another frame,
// so it is another finding rather than a copy of this one.
type Finding struct {
	// Route is the route the framed result ran under. Its Role is the role the
	// frame addressed: an execution is one role per invocation, and the frame
	// names exactly one. Provider, model, effort and profile are what the
	// frame recorded.
	Route qaroute.ResolvedRoute
	// ActorSHA256 and SkillSHA256 are the installed assets the frame's identity
	// block records: what the role actually read. The frame's size bound is
	// reported by the run, not carried by the finding.
	ActorSHA256 string
	SkillSHA256 string
	// Report is the substantive report text, preserved byte for byte. It is
	// never trimmed, normalized or re-encoded: an exact identity cannot be
	// built from text that was changed on the way in.
	Report string
}

// Identity returns the finding's deterministic identity: a digest over the
// frame's identity block and the report text.
//
// The block is the one the frame itself emitted (see reportFrameIdentity), so
// an identity can be recomputed from a retained frame and the report that came
// back from it, and nothing else contributes: no clock, no run, no host, no
// arrival order. Task and evidence are the frame's payload rather than its
// identity, so an aggregation holds the results of one framed task.
//
// A finding the frame could not have produced has no identity and is refused
// here, so a mutated route or an unreadable asset digest cannot enter an
// aggregate as a finding.
func (f Finding) Identity() (string, error) {
	if !validFinding(f) {
		return "", fmt.Errorf("invalid finding")
	}
	block := strings.Join(reportFrameIdentity(f.Route, f.Route.Backend, f.ActorSHA256, f.SkillSHA256), "\n")
	// The two parts are framed as a JSON array rather than concatenated, so no
	// report text can be rearranged into a different block-and-report pair with
	// the same digest.
	encoded, err := json.Marshal([]string{block, f.Report})
	if err != nil {
		return "", err
	}
	digest := sha256.Sum256(encoded)
	return "finding." + hex.EncodeToString(digest[:]), nil
}

// validFinding holds one finding to the facts the frame and the report path
// already guarantee, through the same checks those paths use. Role and route
// are re-validated rather than trusted, because a finding value crosses into
// aggregation as caller-supplied data.
func validFinding(f Finding) bool {
	if _, err := qarole.ValidateSquad([]qarole.RoleID{f.Route.Role}); err != nil || !qaroute.Admits(f.Route.Backend) || !validRouteFor(f.Route, f.Route.Backend) || !validProfile(f.Route) || !validOverrideFields(f.Route.OverrideFields) || !lowerSHA256(f.ActorSHA256) || !lowerSHA256(f.SkillSHA256) {
		return false
	}
	return strings.TrimSpace(f.Report) != "" && utf8.ValidString(f.Report)
}

// AggregateFindings combines several role results into one deterministic result
// set.
//
// Every distinct finding is preserved and only exact duplicates are removed:
// two results are the same finding if and only if their identities match, which
// means every frame identity fact and the report bytes match. There is no vote,
// no majority rule and no ranking, so a finding one role reported while the
// others disagreed stays in the result next to theirs — agreement is not
// evidence, and dropping a minority would hide it. Order comes from the
// findings themselves (role, then identity), so the order they arrived in never
// changes the aggregated result.
func AggregateFindings(findings []Finding) ([]Finding, error) {
	type framedFinding struct {
		finding  Finding
		identity string
	}
	distinct := make([]framedFinding, 0, len(findings))
	seen := make(map[string]struct{}, len(findings))
	for _, finding := range findings {
		identity, err := finding.Identity()
		if err != nil {
			return nil, fmt.Errorf("aggregate findings: %w", err)
		}
		if _, exists := seen[identity]; exists {
			continue
		}
		seen[identity] = struct{}{}
		distinct = append(distinct, framedFinding{finding: finding, identity: identity})
	}
	sort.Slice(distinct, func(first, second int) bool {
		if distinct[first].finding.Route.Role != distinct[second].finding.Route.Role {
			return distinct[first].finding.Route.Role < distinct[second].finding.Route.Role
		}
		return distinct[first].identity < distinct[second].identity
	})
	aggregated := make([]Finding, len(distinct))
	for index, entry := range distinct {
		aggregated[index] = entry.finding
	}
	return aggregated, nil
}
