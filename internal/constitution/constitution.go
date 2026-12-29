// Package constitution reads a project's constitution.md (format v1,
// docs/design/project-constitution.md) and reports one of three inspection
// states before implementation planning: read, not_available or conflict.
package constitution

import (
	"fmt"
	"strings"
)

// State is the pre-implementation inspection verdict for a constitution.
type State string

const (
	// Read: present, parseable, supported version; mandatory entries loaded.
	Read State = "read"
	// NotAvailable: absent, malformed or unsupported version. Fail closed.
	NotAvailable State = "not_available"
	// Conflict: proposed work contradicts a mandatory entry.
	Conflict State = "conflict"
)

// Entry is one mandate or recommendation parsed from a fixed section.
type Entry struct {
	Section   string // one of the five fixed section names
	Text      string // the entry line, verbatim
	Mandatory bool
}

// Document is a parsed, supported constitution.
type Document struct {
	Project string
	Amended string
	Entries []Entry
}

// Mandatory returns every mandatory entry.
func (d *Document) Mandatory() []Entry {
	var out []Entry
	for _, e := range d.Entries {
		if e.Mandatory {
			out = append(out, e)
		}
	}
	return out
}

// Inspection is the outcome of reading a project's constitution.
type Inspection struct {
	State    State
	Document *Document
	// Reason names why a not_available inspection failed closed.
	Reason string
	// Conflicts names the mandatory entries a proposed change contradicts.
	Conflicts []string
}

var fixedSections = []string{"Stack", "Conventions", "Security Restrictions", "Testing Standards", "Technical Decisions"}

// Parse reads constitution.md bytes (format v1) and returns the document.
// A malformed or unsupported file returns an error; the caller maps every
// such error to NotAvailable, never guessing foundations.
func Parse(content []byte) (*Document, error) {
	text := string(content)
	const fence = "---"
	if !strings.HasPrefix(text, fence) {
		return nil, fmt.Errorf("constitution: missing metadata header")
	}
	rest := text[len(fence):]
	end := strings.Index(rest, "\n"+fence)
	if end < 0 {
		return nil, fmt.Errorf("constitution: unterminated metadata header")
	}
	header := rest[:end]
	body := rest[end+len(fence)+1:]
	project, amended, version := "", "", ""
	for _, line := range strings.Split(header, "\n") {
		line = strings.TrimSpace(line)
		if value, ok := strings.CutPrefix(line, "constitution:"); ok {
			version = strings.TrimSpace(value)
			if version != "v1" {
				return nil, fmt.Errorf("constitution: unsupported version %q", version)
			}
		} else if value, ok := strings.CutPrefix(line, "project:"); ok {
			project = strings.TrimSpace(value)
		} else if value, ok := strings.CutPrefix(line, "amended:"); ok {
			amended = strings.TrimSpace(value)
		}
	}
	// The version declaration is part of the v1 header: a header that never
	// declares it is malformed, not an implicit v1 (#505).
	if version == "" || project == "" || amended == "" {
		return nil, fmt.Errorf("constitution: incomplete metadata header")
	}
	doc := &Document{Project: project, Amended: amended}
	section := ""
	for _, line := range strings.Split(body, "\n") {
		trimmed := strings.TrimSpace(line)
		if heading, ok := strings.CutPrefix(trimmed, "## "); ok {
			if !validSection(heading) {
				return nil, fmt.Errorf("constitution: unknown section %q", heading)
			}
			section = heading
			continue
		}
		if section == "" || trimmed == "" {
			continue
		}
		mandatory := false
		text := trimmed
		if after, ok := strings.CutPrefix(trimmed, "mandatory:"); ok {
			mandatory = true
			text = strings.TrimSpace(after)
		}
		doc.Entries = append(doc.Entries, Entry{Section: section, Text: text, Mandatory: mandatory})
	}
	return doc, nil
}

func validSection(name string) bool {
	for _, s := range fixedSections {
		if s == name {
			return true
		}
	}
	return false
}

// Inspect reads a project's constitution from content (nil/empty means the
// file is absent) and reports the inspection state. With no proposed change
// there is no conflict to detect; Conflict comes from Check.
func Inspect(content []byte) Inspection {
	if len(content) == 0 {
		return Inspection{State: NotAvailable, Reason: "absent"}
	}
	doc, err := Parse(content)
	if err != nil {
		return Inspection{State: NotAvailable, Reason: err.Error()}
	}
	return Inspection{State: Read, Document: doc}
}

// Check reports whether a proposed change contradicts the document's
// mandatory entries. Detection is textual per the spec: a proposal names a
// mandate it contradicts. Recommendations never conflict.
func Check(doc *Document, proposal string) Inspection {
	if doc == nil {
		return Inspection{State: NotAvailable, Reason: "absent"}
	}
	var conflicts []string
	for _, e := range doc.Mandatory() {
		if contradicts(e, proposal) {
			conflicts = append(conflicts, fmt.Sprintf("%s: %s", e.Section, e.Text))
		}
	}
	if len(conflicts) > 0 {
		return Inspection{State: Conflict, Document: doc, Conflicts: conflicts}
	}
	return Inspection{State: Read, Document: doc}
}

// contradicts is the textual contradiction test: the proposal explicitly
// references the mandate as something it changes or removes.
func contradicts(e Entry, proposal string) bool {
	return strings.Contains(proposal, e.Text)
}
