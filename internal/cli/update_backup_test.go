package cli

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var updateBackupLine = regexp.MustCompile(`(?m)^backup=(.*)$`)

// assertUpdateBackup checks that a successful apply names a backup only when
// that backup directory was captured under <root>/.cortex (issue #479).
func assertUpdateBackup(t *testing.T, root, stdout string, wantBackup bool) {
	t.Helper()
	if !strings.Contains(stdout, "status=applied\n") {
		t.Fatalf("apply output = %q, want status=applied", stdout)
	}
	match := updateBackupLine.FindStringSubmatch(stdout)
	if !wantBackup {
		if match != nil {
			t.Fatalf("no-op apply reported %q, want no backup line", match[0])
		}
		return
	}
	if match == nil {
		t.Fatalf("apply output = %q, want a backup line", stdout)
	}
	if info, err := os.Stat(filepath.Join(root, ".cortex", match[1])); err != nil || !info.IsDir() {
		t.Fatalf("reported backup %q does not exist: %v", match[1], err)
	}
}

func installBackups(t *testing.T, root string) []string {
	t.Helper()
	names, err := filepath.Glob(filepath.Join(root, ".cortex", "install-*"))
	if err != nil {
		t.Fatal(err)
	}
	return names
}

func TestUpdateApplyReportsOnlyCapturedBackupPerRuntime(t *testing.T) {
	for _, target := range updateRuntimeIDs {
		t.Run(string(target), func(t *testing.T) {
			fixture := newUpdateFixture(t)
			root := updateRootPath(t, fixture, target)
			deps := fixture.dependencies(target)
			args := []string{"update", "--runtime", string(target), "--catalog", fixture.catalog, "--apply"}
			code, stdout, stderr := runUpdateCommand(t, deps, args...)
			if code != exitOK || stderr != "" {
				t.Fatalf("first apply = (%d, %q, %q)", code, stdout, stderr)
			}
			assertUpdateBackup(t, root, stdout, true)
			before := installBackups(t, root)
			code, stdout, stderr = runUpdateCommand(t, deps, args...)
			if code != exitOK || stderr != "" {
				t.Fatalf("no-op apply = (%d, %q, %q)", code, stdout, stderr)
			}
			assertUpdateBackup(t, root, stdout, false)
			if after := installBackups(t, root); len(after) != len(before) {
				t.Fatalf("no-op apply created backups: before %v after %v", before, after)
			}
		})
	}
}

func TestUpdateDirectoryApplyReportsOnlyCapturedBackup(t *testing.T) {
	home := canonicalHome(t)
	target := filepath.Join(home, "agent-skills")
	if err := os.MkdirAll(target, 0o700); err != nil {
		t.Fatal(err)
	}
	directoryLifecycleInstall(t, home, target)
	fixture := newUpdateFixture(t)
	apply := func() string {
		t.Helper()
		var stdout, stderr bytes.Buffer
		code := runWithDependencies(context.Background(), []string{"update", "--target-dir", target, "--catalog", fixture.patched, "--apply"}, &stdout, &stderr, nil, directoryInstallDependencies(t, home), defaultUninstallDependencies())
		if code != exitOK || stderr.Len() != 0 {
			t.Fatalf("apply exit = %d stdout = %q stderr = %q", code, stdout.String(), stderr.String())
		}
		return stdout.String()
	}
	assertUpdateBackup(t, target, apply(), true)
	before := installBackups(t, target)
	assertUpdateBackup(t, target, apply(), false)
	if after := installBackups(t, target); len(after) != len(before) {
		t.Fatalf("no-op apply created backups: before %v after %v", before, after)
	}
}
