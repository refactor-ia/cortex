package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/refactor-ia/cortex/internal/skillroot"
)

const projectConstitutionV1 = `---
constitution: v1
project: example/project
amended: 2026-12-09
---
## Stack
mandatory: the project keeps its existing stack
## Conventions
## Security Restrictions
## Testing Standards
## Technical Decisions
`

// TestDoctorReportsTheProjectConstitution pins issue #450: doctor names the
// working directory's constitution instance state without blocking install.
func TestDoctorReportsTheProjectConstitution(t *testing.T) {
	t.Run("read names the mandatory count", func(t *testing.T) {
		isolateDoctorHome(t)
		dir := t.TempDir()
		t.Chdir(dir)
		if err := os.WriteFile(filepath.Join(dir, "constitution.md"), []byte(projectConstitutionV1), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"doctor"}, &stdout, &stderr, certifiedRunner()); code != exitOK {
			t.Fatalf("doctor = (%d, %q, %q)", code, stdout.String(), stderr.String())
		}
		if !strings.Contains(stdout.String(), "constitution=read mandatory=1\n") {
			t.Fatalf("doctor lacks constitution read line: %q", stdout.String())
		}
	})
	t.Run("malformed is not_available with a reason", func(t *testing.T) {
		isolateDoctorHome(t)
		dir := t.TempDir()
		t.Chdir(dir)
		if err := os.WriteFile(filepath.Join(dir, "constitution.md"), []byte("garbage"), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"doctor"}, &stdout, &stderr, certifiedRunner()); code != exitOK {
			t.Fatalf("doctor = (%d, %q)", code, stdout.String())
		}
		if !strings.Contains(stdout.String(), "constitution=not_available reason=") || strings.Contains(stdout.String(), "constitution=read") {
			t.Fatalf("doctor lacks fail-closed constitution line: %q", stdout.String())
		}
	})
	// #505: a metadata header that declares no version is malformed, so doctor
	// fails closed instead of reporting a supported constitution.
	t.Run("missing version line is not_available", func(t *testing.T) {
		isolateDoctorHome(t)
		dir := t.TempDir()
		t.Chdir(dir)
		versionless := strings.Replace(projectConstitutionV1, "constitution: v1\n", "", 1)
		if err := os.WriteFile(filepath.Join(dir, "constitution.md"), []byte(versionless), 0o600); err != nil {
			t.Fatal(err)
		}
		var stdout, stderr bytes.Buffer
		if code := Run(context.Background(), []string{"doctor"}, &stdout, &stderr, certifiedRunner()); code != exitOK {
			t.Fatalf("doctor = (%d, %q)", code, stdout.String())
		}
		if !strings.Contains(stdout.String(), "constitution=not_available reason=") || strings.Contains(stdout.String(), "constitution=read") {
			t.Fatalf("doctor accepted a versionless constitution: %q", stdout.String())
		}
	})
}

// TestUninstallNeverRemovesTheProjectConstitution pins issue #450: uninstall
// removes only Cortex-owned projections; the project's constitution.md is
// user-owned content and survives every uninstall path.
func TestUninstallNeverRemovesTheProjectConstitution(t *testing.T) {
	home := isolateDoctorHome(t)
	roots := must(skillroot.ResolveUninstallRoots(skillroot.Inputs{Home: home}))
	_, _ = writeInstalled(t, roots[0], "alpha")
	dir := t.TempDir()
	t.Chdir(dir)
	mustOK(os.WriteFile(filepath.Join(dir, "constitution.md"), []byte(projectConstitutionV1), 0o600))
	var stdout, stderr bytes.Buffer
	code := Run(context.Background(), []string{"uninstall"}, &stdout, &stderr, certifiedRunner())
	if code != exitOK {
		t.Fatalf("uninstall = (%d, %q, %q)", code, stdout.String(), stderr.String())
	}
	content, err := os.ReadFile(filepath.Join(dir, "constitution.md"))
	if err != nil || string(content) != projectConstitutionV1 {
		t.Fatalf("uninstall mutated the project constitution: %v", err)
	}
}

// TestNoCommandMutatesTheProjectConstitution pins issue #450: install,
// update and uninstall never create, edit or delete the project's
// constitution.md as a side effect; amendments are explicit human changes.
func TestNoCommandMutatesTheProjectConstitution(t *testing.T) {
	home := isolateDoctorHome(t)
	dir := t.TempDir()
	t.Chdir(dir)
	mustOK(os.WriteFile(filepath.Join(dir, "constitution.md"), []byte(projectConstitutionV1), 0o600))
	for _, operation := range []string{"install", "update"} {
		var stdout, stderr bytes.Buffer
		if code := runWithInstallDependencies(context.Background(), []string{operation}, &stdout, &stderr, uncertifiedRunner(), compatibleInstallDependencies(t, home)); code != exitOK {
			t.Fatalf("%s = (%d, %q, %q)", operation, code, stdout.String(), stderr.String())
		}
		content, err := os.ReadFile(filepath.Join(dir, "constitution.md"))
		if err != nil || string(content) != projectConstitutionV1 {
			t.Fatalf("%s mutated the constitution: %v", operation, err)
		}
	}
	for _, args := range [][]string{{"doctor"}, {"uninstall"}} {
		var stdout, stderr bytes.Buffer
		Run(context.Background(), args, &stdout, &stderr, certifiedRunner())
		content, err := os.ReadFile(filepath.Join(dir, "constitution.md"))
		if err != nil || string(content) != projectConstitutionV1 {
			t.Fatalf("%v mutated the constitution: %v", args, err)
		}
	}
}
