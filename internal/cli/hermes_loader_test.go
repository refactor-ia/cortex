package cli

import (
	"bytes"
	"context"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// hermesEnabledSkillNames asks the real Hermes skill loader which skills it
// would load for one profile, under an isolated environment and profile home,
// and returns the enabled skill names it reported.
func hermesEnabledSkillNames(t *testing.T, hermes, home, profile string) map[string]bool {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	command := exec.CommandContext(ctx, hermes, "skills", "list", "-p", profile, "--source", "local", "--enabled-only")
	command.Dir = t.TempDir()
	command.Env = []string{
		"HOME=" + home,
		"HERMES_HOME=" + filepath.Join(home, ".hermes"),
		"XDG_CONFIG_HOME=" + filepath.Join(home, ".config"),
		"XDG_CACHE_HOME=" + filepath.Join(home, ".cache"),
		"XDG_DATA_HOME=" + filepath.Join(home, ".local", "share"),
		"PATH=" + os.Getenv("PATH"),
		"LC_ALL=C.UTF-8",
		"LANG=C.UTF-8",
		"NO_COLOR=1",
		"TERM=dumb",
	}
	var stdout, stderr bytes.Buffer
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		t.Fatalf("hermes skills list failed: %v stdout=%q stderr=%q", err, stdout.String(), stderr.String())
	}
	names := map[string]bool{}
	for _, line := range strings.Split(stdout.String(), "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "│") {
			continue
		}
		cells := strings.Split(line, "│")
		if len(cells) < 2 {
			continue
		}
		name := strings.TrimSpace(cells[1])
		if name == "" || name == "Name" {
			continue
		}
		names[name] = true
	}
	return names
}

// #506 / #498: the emitted SKILL.md files must be accepted by the real Hermes
// skill loader against a scratch profile directory, not only by Cortex's own
// structural parser. The test installs into a named Hermes profile and asks
// Hermes itself which skills it would load for that profile.
func TestInstalledHermesProfileSkillsParseWithHermesLoader(t *testing.T) {
	hermes, err := exec.LookPath("hermes")
	if err != nil {
		t.Skip("hermes binary is not on PATH; the real Hermes skill loader is required")
	}
	home := canonicalHome(t)
	var stdout, stderr bytes.Buffer
	if code := runWithInstallDependencies(context.Background(), []string{"install", "--hermes-profile", "fleet"}, &stdout, &stderr, compatibleRunnerAllDetected(), compatibleInstallDependencies(t, home)); code != exitOK || stderr.Len() != 0 {
		t.Fatalf("install = (%d, %q, %q)", code, stdout.String(), stderr.String())
	}
	installed, err := filepath.Glob(filepath.Join(home, ".hermes", "profiles", "fleet", "skills", "cortex-*", "SKILL.md"))
	if err != nil || len(installed) == 0 {
		t.Fatalf("installed hermes skills = %q, %v", installed, err)
	}
	loaded := hermesEnabledSkillNames(t, hermes, home, "fleet")
	if len(loaded) != len(installed) {
		t.Fatalf("Hermes loaded %d skills (%v), want %d", len(loaded), loaded, len(installed))
	}
	for _, path := range installed {
		name := filepath.Base(filepath.Dir(path))
		if !loaded[name] {
			t.Fatalf("Hermes skill loader did not accept %s: loaded %v", name, loaded)
		}
	}
}

// The loader check above is only meaningful if the loader actually parses the
// frontmatter: a skill whose YAML diverges from Cortex's own structural belief
// must not be reported under its declared name. Cortex's hand parser accepts
// this file; Hermes reports it differently, which is exactly the divergence
// the loader test exists to catch.
func TestHermesLoaderRejectsDivergedFrontmatter(t *testing.T) {
	hermes, err := exec.LookPath("hermes")
	if err != nil {
		t.Skip("hermes binary is not on PATH; the real Hermes skill loader is required")
	}
	home := canonicalHome(t)
	skill := filepath.Join(home, ".hermes", "profiles", "broken", "skills", "cortex-broken", "SKILL.md")
	if err := os.MkdirAll(filepath.Dir(skill), 0o700); err != nil {
		t.Fatal(err)
	}
	broken := "---\nname: \"cortex-broken\"\ndescription: [unclosed\nlicense: \"CC-BY-SA-4.0\"\nmetadata:\n  cortex-family: \"documentation\"\n---\n\n# Broken\n"
	if err := os.WriteFile(skill, []byte(broken), 0o600); err != nil {
		t.Fatal(err)
	}
	if loaded := hermesEnabledSkillNames(t, hermes, home, "broken"); loaded["cortex-broken"] {
		t.Fatalf("Hermes loader accepted a diverged frontmatter as cortex-broken: %v", loaded)
	}
}
