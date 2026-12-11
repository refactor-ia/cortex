package qacriteria_test

import (
	"reflect"
	"testing"

	"github.com/refactor-ia/cortex/internal/qacriteria"
	"github.com/refactor-ia/cortex/internal/qarole"
)

// TestResolveSpecBoundaries pins the boundaries of the caller-first policy
// that the main tests do not reach: an empty source resolves to the role
// criteria, an empty source next to a non-empty one is ambiguous, criterion
// names match exactly, and the caller's slice is never mutated.
func TestResolveSpecBoundaries(t *testing.T) {
	if got := qacriteria.Resolve(qarole.TestRunner, qacriteria.Source{Criteria: nil}); got.Status != qacriteria.StatusResolved ||
		!reflect.DeepEqual(got.Criteria, []qarole.Criterion{"test-execution", "test-assessment"}) {
		t.Fatalf("nil-criteria source = %+v", got)
	}
	if got := qacriteria.Resolve(qarole.TestRunner, qacriteria.Source{}, qacriteria.Source{Criteria: []qacriteria.CallerCriterion{{Criterion: "test-execution", Content: "x"}}}); got.Status != qacriteria.StatusAmbiguous || got.Criteria != nil {
		t.Fatalf("empty + non-empty source = %+v, want ambiguous with no criteria", got)
	}
	if got := qacriteria.Resolve(qarole.TestRunner, qacriteria.Source{Criteria: []qacriteria.CallerCriterion{{Criterion: "Test-Execution", Content: "x"}}}); got.Status != qacriteria.StatusResolved ||
		!reflect.DeepEqual(got.Criteria, []qarole.Criterion{"Test-Execution", "test-execution", "test-assessment"}) {
		t.Fatalf("case variant = %+v, want exact matching", got)
	}
	source := qacriteria.Source{Criteria: []qacriteria.CallerCriterion{{Criterion: "boundaries", Content: "b"}, {Criterion: "assumptions", Content: "a"}}}
	first, second := qacriteria.Resolve(qarole.AdversarialTester, source), qacriteria.Resolve(qarole.AdversarialTester, source)
	want := []qarole.Criterion{"boundaries", "assumptions", "failure-behavior"}
	if first.Status != qacriteria.StatusResolved || !reflect.DeepEqual(first.Criteria, want) || !reflect.DeepEqual(second.Criteria, want) ||
		len(source.Criteria) != 2 || source.Criteria[0].Criterion != "boundaries" || source.Criteria[1].Criterion != "assumptions" {
		t.Fatalf("Resolve() = %+v / %+v, want %q with the caller slice unchanged", first, second, want)
	}
}
