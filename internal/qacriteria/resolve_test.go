package qacriteria_test

import (
	"reflect"
	"testing"

	"github.com/refactor-ia/cortex/internal/qacriteria"
	"github.com/refactor-ia/cortex/internal/qarole"
)

func TestResolveSupportsEveryTaskType(t *testing.T) {
	for _, tc := range []struct {
		taskType qarole.RoleID
		criteria []qarole.Criterion
	}{
		{qarole.RequirementsAnalyst, []qarole.Criterion{"ambiguity", "completeness", "consistency", "testability"}},
		{qarole.TestDesigner, []qarole.Criterion{"test-conditions", "coverage-rationale"}},
		{qarole.ExploratoryTester, []qarole.Criterion{"behavior-observations", "reproducibility"}},
		{qarole.AdversarialTester, []qarole.Criterion{"assumptions", "boundaries", "failure-behavior"}},
		{qarole.TestRunner, []qarole.Criterion{"test-execution", "test-assessment"}},
		{qarole.EvidenceAuditor, []qarole.Criterion{"evidence-sufficiency", "attribution", "uncertainty"}},
	} {
		t.Run(string(tc.taskType), func(t *testing.T) {
			got := qacriteria.Resolve(tc.taskType)
			if got.Status != qacriteria.StatusResolved || got.TaskType != tc.taskType || !reflect.DeepEqual(got.Criteria, tc.criteria) {
				t.Fatalf("Resolve(%q) = %+v, want resolved criteria %q", tc.taskType, got, tc.criteria)
			}
		})
	}
}

func TestResolvePutsCallerCriteriaFirst(t *testing.T) {
	source := qacriteria.Source{Criteria: []qacriteria.CallerCriterion{
		{Criterion: "consistency", Content: "caller consistency reading"},
		{Criterion: "product-consistency", Content: "caller product consistency reading"},
	}}

	got := qacriteria.Resolve(qarole.RequirementsAnalyst, source)
	want := []qarole.Criterion{"consistency", "product-consistency", "ambiguity", "completeness", "testability"}
	if got.Status != qacriteria.StatusResolved || !reflect.DeepEqual(got.Criteria, want) {
		t.Fatalf("Resolve() = %+v, want caller criteria first with role criteria after them %q", got, want)
	}
}

func TestResolveKeepsCallerOrderDeterministic(t *testing.T) {
	source := qacriteria.Source{Criteria: []qacriteria.CallerCriterion{
		{Criterion: "testability", Content: "caller testability reading"},
		{Criterion: "ambiguity", Content: "caller ambiguity reading"},
	}}

	got := qacriteria.Resolve(qarole.RequirementsAnalyst, source)
	want := []qarole.Criterion{"testability", "ambiguity", "completeness", "consistency"}
	if !reflect.DeepEqual(got.Criteria, want) {
		t.Fatalf("Resolve() criteria = %q, want %q", got.Criteria, want)
	}
}

func TestResolveDeduplicatesExactly(t *testing.T) {
	source := qacriteria.Source{Criteria: []qacriteria.CallerCriterion{
		{Criterion: "ambiguity", Content: "caller ambiguity reading"},
		{Criterion: "ambiguity", Content: "caller ambiguity reading"},
		{Criterion: "Ambiguity", Content: "caller capitalised reading"},
	}}

	got := qacriteria.Resolve(qarole.RequirementsAnalyst, source)
	want := []qarole.Criterion{"ambiguity", "Ambiguity", "completeness", "consistency", "testability"}
	if got.Status != qacriteria.StatusResolved || !reflect.DeepEqual(got.Criteria, want) {
		t.Fatalf("Resolve() = %+v, want exact deduplication %q", got, want)
	}

	unchanged := []qacriteria.CallerCriterion{
		{Criterion: "ambiguity", Content: "caller ambiguity reading"},
		{Criterion: "ambiguity", Content: "caller ambiguity reading"},
		{Criterion: "Ambiguity", Content: "caller capitalised reading"},
	}
	if !reflect.DeepEqual(source.Criteria, unchanged) {
		t.Fatalf("Resolve() mutated the caller criteria: %+v", source.Criteria)
	}
}

func TestResolveReportsUnknownTaskType(t *testing.T) {
	for _, tc := range []struct {
		name     string
		taskType qarole.RoleID
		sources  []qacriteria.Source
	}{
		{"unsupported role", "security-audit", nil},
		{"provider-specific role", "qwen-test-runner", nil},
		{"empty task type", "", nil},
		{"unsupported role stays unknown with two sources", "security-audit", []qacriteria.Source{
			{Criteria: []qacriteria.CallerCriterion{{Criterion: "ambiguity", Content: "first"}}},
			{Criteria: []qacriteria.CallerCriterion{{Criterion: "testability", Content: "second"}}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := qacriteria.Resolve(tc.taskType, tc.sources...)
			if got.Status != qacriteria.StatusUnknown || got.TaskType != tc.taskType || got.Criteria != nil {
				t.Fatalf("Resolve(%q) = %+v, want unknown with no criteria", tc.taskType, got)
			}
		})
	}
}

func TestResolveReportsAmbiguousRequest(t *testing.T) {
	for _, tc := range []struct {
		name    string
		sources []qacriteria.Source
	}{
		{"more than one caller source", []qacriteria.Source{
			{Criteria: []qacriteria.CallerCriterion{{Criterion: "ambiguity", Content: "first source"}}},
			{Criteria: []qacriteria.CallerCriterion{{Criterion: "testability", Content: "second source"}}},
		}},
		{"same criterion with conflicting content", []qacriteria.Source{
			{Criteria: []qacriteria.CallerCriterion{
				{Criterion: "ambiguity", Content: "first reading"},
				{Criterion: "ambiguity", Content: "second reading"},
			}},
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got := qacriteria.Resolve(qarole.RequirementsAnalyst, tc.sources...)
			if got.Status != qacriteria.StatusAmbiguous || got.TaskType != qarole.RequirementsAnalyst || got.Criteria != nil {
				t.Fatalf("Resolve() = %+v, want ambiguous with no criteria", got)
			}
		})
	}
}

func TestResolveTriangulatesCombinedOrderOnASecondTaskType(t *testing.T) {
	source := qacriteria.Source{Criteria: []qacriteria.CallerCriterion{
		{Criterion: "test-execution", Content: "caller test execution reading"},
		{Criterion: "coverage-rationale", Content: "caller coverage reading"},
	}}

	got := qacriteria.Resolve(qarole.TestRunner, source)
	want := []qarole.Criterion{"test-execution", "coverage-rationale", "test-assessment"}
	if got.Status != qacriteria.StatusResolved || got.TaskType != qarole.TestRunner || !reflect.DeepEqual(got.Criteria, want) {
		t.Fatalf("Resolve() = %+v, want %q", got, want)
	}
}

func TestResolveTriangulatesFullCallerOverride(t *testing.T) {
	source := qacriteria.Source{Criteria: []qacriteria.CallerCriterion{
		{Criterion: "uncertainty", Content: "caller uncertainty reading"},
		{Criterion: "attribution", Content: "caller attribution reading"},
		{Criterion: "evidence-sufficiency", Content: "caller sufficiency reading"},
	}}

	got := qacriteria.Resolve(qarole.EvidenceAuditor, source)
	want := []qarole.Criterion{"uncertainty", "attribution", "evidence-sufficiency"}
	if got.Status != qacriteria.StatusResolved || !reflect.DeepEqual(got.Criteria, want) {
		t.Fatalf("Resolve() = %+v, want the caller order alone %q", got, want)
	}

	empty := qacriteria.Resolve(qarole.EvidenceAuditor, qacriteria.Source{})
	if !reflect.DeepEqual(empty.Criteria, []qarole.Criterion{"evidence-sufficiency", "attribution", "uncertainty"}) {
		t.Fatalf("Resolve() with an empty caller source = %q, want the role criteria", empty.Criteria)
	}
}
