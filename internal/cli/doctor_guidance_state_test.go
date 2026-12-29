package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// daggerDoctorGuidanceStates reads the guidance= field of every doctor runtime
// line, keyed by runtime id.
func doctorGuidanceStatesByRuntime(t *testing.T, output string) map[string]string {
	t.Helper()
	states := map[string]string{}
	for _, line := range strings.Split(strings.TrimSuffix(output, "\n"), "\n") {
		if !strings.HasPrefix(line, "runtime=") {
			continue
		}
		fields := strings.Fields(line)
		id := strings.TrimPrefix(fields[0], "runtime=")
		for _, field := range fields {
			if value, ok := strings.CutPrefix(field, "guidance="); ok {
				states[id] = value
			}
		}
	}
	return states
}

// #504: doctor reports each runtime's constitution guidance state per
// docs/design/project-constitution.md section 6 — present-and-current,
// drifted (preserved, never overwritten) or absent — so an externally edited
// projection is visible instead of reading as a plain present runtime.
func TestDoctorReportsConstitutionGuidanceStatePerRuntime(t *testing.T) {
	home := canonicalHome(t)
	t.Setenv("HOME", home)
	t.Setenv("PI_CODING_AGENT_DIR", "")
	t.Setenv("CLAUDE_CONFIG_DIR", "")
	readyQABackends(t)
	doctor := func() map[string]string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"doctor"}, &stdout, &stderr, certifiedRunner()); code != exitOK || stderr.Len() != 0 {
			t.Fatalf("doctor = (%d, %q, %q)", code, stdout.String(), stderr.String())
		}
		return doctorGuidanceStatesByRuntime(t, stdout.String())
	}
	wantAll := func(state string) {
		t.Helper()
		got := doctor()
		if len(got) != 4 {
			t.Fatalf("guidance fields per runtime = %v, want one field on each of the four runtimes", got)
		}
		for _, id := range []string{"pi", "opencode", "claude-code", "hermes"} {
			if got[id] != state {
				t.Fatalf("%s guidance = %q, want %q (all = %v)", id, got[id], state, got)
			}
		}
	}
	// Nothing installed: the guidance is absent on every runtime.
	wantAll("absent")
	// Install projects the constitution guidance on every present runtime.
	var stdout, stderr bytes.Buffer
	if code := runWithInstallDependencies(context.Background(), []string{"install"}, &stdout, &stderr, uncertifiedRunner(), compatibleInstallDependencies(t, home)); code != exitOK || stderr.Len() != 0 {
		t.Fatalf("install = (%d, %q, %q)", code, stdout.String(), stderr.String())
	}
	wantAll("current")
	// An external edit of the projected Pi guidance is user-owned drift: doctor
	// names it drifted for Pi only, keeps the other runtimes current, and never
	// rewrites the edited bytes.
	piGuidance := filepath.Join(home, ".pi", "agent", "skills", "cortex-constitution", "SKILL.md")
	edited := append(must(os.ReadFile(piGuidance)), []byte("\nExternal edit.\n")...)
	if err := os.WriteFile(piGuidance, edited, 0o600); err != nil {
		t.Fatal(err)
	}
	got := doctor()
	if got["pi"] != "drifted" || got["opencode"] != "current" || got["claude-code"] != "current" || got["hermes"] != "current" {
		t.Fatalf("drifted guidance states = %v, want pi drifted and others current", got)
	}
	if after, err := os.ReadFile(piGuidance); err != nil || !bytes.Equal(after, edited) {
		t.Fatalf("doctor changed the drifted guidance: %v", err)
	}
	// Removing the projection reports it absent again.
	if err := os.Remove(piGuidance); err != nil {
		t.Fatal(err)
	}
	if got := doctor(); got["pi"] != "absent" || got["claude-code"] != "current" {
		t.Fatalf("missing guidance states = %v, want pi absent and claude-code current", got)
	}
}
