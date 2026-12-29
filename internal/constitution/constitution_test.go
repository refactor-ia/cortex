package constitution

import (
	"strings"
	"testing"
)

const validV1 = `---
constitution: v1
project: refactor-ia/cortex
amended: 2026-12-09
---
## Stack
mandatory: Go modules only; no new dependency without a named risk
Prefer the standard library where it suffices

## Conventions
mandatory: conventional commits
Use present tense in commit subjects

## Security Restrictions
mandatory: never read or transmit secrets
## Testing Standards
mandatory: go test ./... -count=1 green before merge
## Technical Decisions
Bubble Tea v2 for the configurator
`

func TestParseValidV1(t *testing.T) {
	doc, err := Parse([]byte(validV1))
	if err != nil {
		t.Fatalf("valid v1 failed to parse: %v", err)
	}
	if doc.Project != "refactor-ia/cortex" || doc.Amended != "2026-12-09" {
		t.Fatalf("metadata = %q/%q", doc.Project, doc.Amended)
	}
	mandatory := doc.Mandatory()
	if len(mandatory) != 4 {
		t.Fatalf("mandatory entries = %d, want 4", len(mandatory))
	}
	if doc.Entries[0].Section != "Stack" || !doc.Entries[0].Mandatory {
		t.Fatalf("first entry = %+v", doc.Entries[0])
	}
	if doc.Entries[1].Mandatory {
		t.Fatal("unmarked entry parsed as mandatory; recommendations must never be policy")
	}
}

func TestInspectStates(t *testing.T) {
	if ins := Inspect(nil); ins.State != NotAvailable || ins.Reason != "absent" {
		t.Fatalf("absent = %+v", ins)
	}
	if ins := Inspect([]byte("not a constitution")); ins.State != NotAvailable || !strings.Contains(ins.Reason, "metadata header") {
		t.Fatalf("malformed = %+v", ins)
	}
	if ins := Inspect([]byte(validV1)); ins.State != Read || ins.Document == nil {
		t.Fatalf("valid = %+v", ins)
	}
}

func TestInspectUnsupportedVersion(t *testing.T) {
	content := strings.Replace(validV1, "constitution: v1", "constitution: v2", 1)
	if ins := Inspect([]byte(content)); ins.State != NotAvailable || !strings.Contains(ins.Reason, "unsupported version") {
		t.Fatalf("v2 = %+v", ins)
	}
}

func TestInspectMalformedVariants(t *testing.T) {
	cases := map[string]string{
		"missing project":     strings.Replace(validV1, "project: refactor-ia/cortex\n", "", 1),
		"missing amended":     strings.Replace(validV1, "amended: 2026-12-09\n", "", 1),
		"missing version":     strings.Replace(validV1, "constitution: v1\n", "", 1),
		"unterminated header": strings.Replace(validV1, "---\n## Stack", "## Stack", 1),
		"unknown section":     strings.Replace(validV1, "## Stack", "## Made Up", 1),
	}
	for name, content := range cases {
		if ins := Inspect([]byte(content)); ins.State != NotAvailable {
			t.Fatalf("%s = %+v, want not_available", name, ins)
		}
	}
}

// #505: the spec makes `constitution: v1` part of the metadata header, so a
// header that declares no version at all is malformed and fails closed; a
// missing line is not the same as a supported version.
func TestInspectMalformedHeaderWithoutVersion(t *testing.T) {
	content := strings.Replace(validV1, "constitution: v1\n", "", 1)
	if ins := Inspect([]byte(content)); ins.State != NotAvailable || ins.Document != nil {
		t.Fatalf("versionless header = %+v, want not_available", ins)
	}
	if _, err := Parse([]byte(content)); err == nil {
		t.Fatal("Parse accepted a metadata header without the constitution version line")
	}
}

func TestCheckConflictOnlyForMandatory(t *testing.T) {
	doc, err := Parse([]byte(validV1))
	if err != nil {
		t.Fatal(err)
	}
	// A proposal that names a mandatory mandate contradicts it.
	ins := Check(doc, "switch the build to vendored directories instead of Go modules only; no new dependency without a named risk")
	if ins.State != Conflict || len(ins.Conflicts) != 1 || !strings.Contains(ins.Conflicts[0], "Stack") {
		t.Fatalf("mandatory contradiction = %+v", ins)
	}
	// Naming only a recommendation conflicts with nothing.
	ins = Check(doc, "use imperative mood in commit subjects")
	if ins.State != Read {
		t.Fatalf("recommendation produced %q; recommendations never conflict", ins.State)
	}
}

func TestCheckFailClosedWithoutDocument(t *testing.T) {
	if ins := Check(nil, "anything"); ins.State != NotAvailable {
		t.Fatalf("no document = %+v, want not_available", ins)
	}
}
