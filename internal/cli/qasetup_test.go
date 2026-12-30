package cli

import (
	"bytes"
	"context"
	"encoding/json"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/refactor-ia/cortex/internal/qarole"
	"github.com/refactor-ia/cortex/internal/qaroute"
)

func runQASetupFixture(t *testing.T, args ...string) (int, string, string) {
	t.Helper()
	original := qaPiResolver
	qaPiResolver = fixturePi{must(os.Executable())}
	t.Cleanup(func() { qaPiResolver = original })
	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	code := Run(context.Background(), append([]string{"qa", "setup"}, args...), stdout, stderr, nil)
	return code, stdout.String(), stderr.String()
}

func readQAProfileRoutes(t *testing.T, catalog string) map[string]map[string]qaProfileRoute {
	t.Helper()
	var parsed qaProfileFile
	mustOK(json.Unmarshal(must(os.ReadFile(filepath.Join(catalog, "cortex", "qa-profiles.json"))), &parsed))
	return parsed.Profiles[parsed.DefaultProfile].Routes
}

// S3: --role writes only that role's route for the selected backend and
// preserves every other role and backend route.
func TestQASetupRoleWritesOnlyThatRole(t *testing.T) {
	catalog := qaSetupCatalogFixture(t)
	if code, _, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "openai-codex", "--model", "gpt-5.6-terra"); code != exitOK {
		t.Fatalf("base setup = %d %q", code, stderr)
	}
	if code, _, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "anthropic", "--model", "opus", "--backend", "claude"); code != exitOK {
		t.Fatalf("claude setup = %d %q", code, stderr)
	}
	before := readQAProfileRoutes(t, catalog)
	target := string(qarole.Catalog()[0].ID)
	code, stdout, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "anthropic", "--model", "sonnet", "--backend", "claude", "--effort", "low", "--role", target)
	if code != exitOK || stderr != "" {
		t.Fatalf("role setup = %d stdout %q stderr %q", code, stdout, stderr)
	}
	want := "qa route profile written to " + filepath.Join(catalog, "cortex", "qa-profiles.json") + " (role " + target + " -> claude: anthropic/sonnet effort=low)\n"
	if stdout != want {
		t.Fatalf("stdout = %q, want %q", stdout, want)
	}
	after := readQAProfileRoutes(t, catalog)
	if len(after) != len(before) {
		t.Fatalf("roles = %d, want %d", len(after), len(before))
	}
	for role, byBackend := range before {
		for backend, route := range byBackend {
			expected := route
			if role == target && backend == "claude" {
				expected = qaProfileRoute{Provider: "anthropic", Model: "sonnet", Effort: "low"}
			}
			if after[role][backend] != expected {
				t.Fatalf("route %s/%s = %+v, want %+v", role, backend, after[role][backend], expected)
			}
		}
	}
}

// S3: --role on an empty catalog writes just that role.
func TestQASetupRoleOnFreshCatalogWritesOneRole(t *testing.T) {
	catalog := qaSetupCatalogFixture(t)
	target := string(qarole.Catalog()[1].ID)
	if code, _, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "openai-codex", "--model", "gpt-5.6-terra", "--role", target); code != exitOK {
		t.Fatalf("role setup = %d %q", code, stderr)
	}
	routes := readQAProfileRoutes(t, catalog)
	if len(routes) != 1 || routes[target]["pi"] != (qaProfileRoute{Provider: "openai-codex", Model: "gpt-5.6-terra", Effort: "high"}) {
		t.Fatalf("routes = %+v", routes)
	}
}

// #530: a dangling --role — either a flag token consumed as the previous
// flag's value or a lone trailing token — is refused with invalid_arguments
// before any profile write instead of rewriting every role.
func TestQASetupRefusesDanglingFlagArguments(t *testing.T) {
	catalog := qaSetupCatalogFixture(t)
	if code, _, stderr := runQASetupFixture(t, "--catalog", catalog, "--backend", "claude", "--provider", "anthropic", "--model", "opus", "--role", "test-runner"); code != exitOK {
		t.Fatalf("role setup = %d %q", code, stderr)
	}
	path := filepath.Join(catalog, "cortex", "qa-profiles.json")
	before := must(os.ReadFile(path))
	for name, args := range map[string][]string{
		"flag token consumed as value": {"--catalog", catalog, "--backend", "claude", "--provider", "p", "--model", "--role"},
		"trailing dangling role":       {"--catalog", catalog, "--backend", "claude", "--provider", "p", "--model", "m", "--role"},
		"trailing dangling provider":   {"--catalog", catalog, "--backend", "claude", "--model", "m", "--provider"},
	} {
		code, stdout, stderr := runQASetupFixture(t, args...)
		if code != exitUsage || stdout != "" || stderr != "error=invalid_arguments\n"+qaSetupUsageLine {
			t.Fatalf("%s = (%d, %q, %q), want invalid_arguments", name, code, stdout, stderr)
		}
		if after := must(os.ReadFile(path)); !bytes.Equal(before, after) {
			t.Fatalf("%s rewrote the profile: %s", name, after)
		}
	}
}

// S3: an unknown role is refused, valid ids listed, file unchanged.
func TestQASetupRefusesUnknownRole(t *testing.T) {
	catalog := qaSetupCatalogFixture(t)
	if code, _, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "openai-codex", "--model", "gpt-5.6-terra"); code != exitOK {
		t.Fatalf("base setup = %d %q", code, stderr)
	}
	path := filepath.Join(catalog, "cortex", "qa-profiles.json")
	before := must(os.ReadFile(path))
	code, stdout, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "openai-codex", "--model", "gpt-5.6-terra", "--role", "no-such-role")
	if code != exitUsage || stdout != "" {
		t.Fatalf("unknown role = %d stdout %q", code, stdout)
	}
	ids := make([]string, 0, len(qarole.Catalog()))
	for _, contract := range qarole.Catalog() {
		ids = append(ids, string(contract.ID))
	}
	want := "error=unknown_role\nrole=no-such-role\nvalid roles:\n" + strings.Join(ids, "\n") + "\n"
	if stderr != want {
		t.Fatalf("stderr = %q, want %q", stderr, want)
	}
	if after := must(os.ReadFile(path)); !bytes.Equal(before, after) {
		t.Fatalf("profile changed after refusal:\n%s", after)
	}
}

func TestQASetupRolePreservesValidSiblingProfiles(t *testing.T) {
	catalog := qaSetupCatalogFixture(t)
	path := filepath.Join(catalog, "cortex", "qa-profiles.json")
	before := `{"schemaVersion":1,"defaultProfile":"mine","profiles":{"mine":{"routes":{"test-runner":{"claude":{"provider":"p","model":"old","effort":"high"},"pi":{"model":"pi-model"}},"adversarial-tester":{"claude":{"model":"sibling"}}}},"other":{"routes":{"test-runner":{"opencode":{"provider":"other","model":"other-model"}}}}}}`
	mustOK(os.MkdirAll(filepath.Dir(path), 0o700))
	mustOK(os.WriteFile(path, []byte(before), 0o600))
	code, stdout, stderr := runQASetupFixture(t, "--catalog", catalog, "--backend", "claude", "--provider", "p", "--model", "new", "--role", "test-runner")
	if code != exitOK || stderr != "" || !strings.Contains(stdout, "qa route profile written") {
		t.Fatalf("valid profile = %d stdout %q stderr %q", code, stdout, stderr)
	}
	after := must(os.ReadFile(path))
	if _, valid := qaroute.ProfileIDs(after); !valid {
		t.Fatal("written profile rejected by runtime decoder")
	}
	var got, want any
	mustOK(json.Unmarshal(after, &got))
	mustOK(json.Unmarshal([]byte(strings.Replace(before, `"model":"old"`, `"model":"new"`, 1)), &want))
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("modified more than the requested route:\n%s", after)
	}
}

func TestQASetupRoleRefusesSchemaInvalidProfileUnchanged(t *testing.T) {
	valid := `{"schemaVersion":1,"defaultProfile":"mine","profiles":{"mine":{"routes":{"test-runner":{"pi":{"provider":"p","model":"m","effort":"high"}}}}}}`
	for _, testCase := range []struct{ name, old, replacement string }{
		{"unknown root field", `"schemaVersion":1`, `"schemaVersion":1,"note":"x"`},
		{"unknown profile field", `"mine":{"routes"`, `"mine":{"note":"x","routes"`},
		{"unknown route field", `"effort":"high"`, `"effort":"high","note":"x"`},
		{"unsupported schema", `"schemaVersion":1`, `"schemaVersion":2`},
		{"missing default", `"defaultProfile":"mine",`, ``},
		{"nonexistent default", `"defaultProfile":"mine"`, `"defaultProfile":"absent"`},
		{"nonobject routes", `"routes":{"test-runner":{"pi":{"provider":"p","model":"m","effort":"high"}}}`, `"routes":null`},
		{"unknown role", `"test-runner"`, `"unknown-role"`},
		{"unknown backend", `"pi"`, `"unknown-backend"`},
		{"nontext route", `"model":"m"`, `"model":42`},
		{"oversized route", `"model":"m"`, `"model":"` + strings.Repeat("m", 129) + `"`},
		{"duplicate member", `"model":"m"`, `"model":"m","model":"other"`},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			catalog := qaSetupCatalogFixture(t)
			path := filepath.Join(catalog, "cortex", "qa-profiles.json")
			before := []byte(strings.Replace(valid, testCase.old, testCase.replacement, 1) + "\n")
			if !json.Valid(before) {
				t.Fatal("fixture must be valid JSON")
			}
			mustOK(os.MkdirAll(filepath.Dir(path), 0o700))
			mustOK(os.WriteFile(path, before, 0o600))
			code, stdout, stderr := runQASetupFixture(t, "--catalog", catalog, "--backend", "claude", "--provider", "p2", "--model", "m2", "--role", "adversarial-tester")
			if code != exitFailure || stdout != "" || !strings.HasPrefix(stderr, "error=setup_failed\n") {
				t.Errorf("invalid profile = %d stdout %q stderr %q", code, stdout, stderr)
			}
			if after := must(os.ReadFile(path)); !bytes.Equal(before, after) {
				t.Errorf("invalid profile was rewritten:\n%s", after)
			}
		})
	}
}

func TestQASetupRoleRefusesInvalidMergedProfile(t *testing.T) {
	for _, existing := range []bool{false, true} {
		name := "fresh"
		if existing {
			name = "existing"
		}
		t.Run(name, func(t *testing.T) {
			catalog := qaSetupCatalogFixture(t)
			path := filepath.Join(catalog, "cortex", "qa-profiles.json")
			var before []byte
			if existing {
				code, _, stderr := runQASetupFixture(t, "--catalog", catalog, "--backend", "claude", "--provider", "p", "--model", "m", "--role", "test-runner")
				if code != exitOK {
					t.Fatalf("seed role = %d %q", code, stderr)
				}
				before = must(os.ReadFile(path))
			}
			code, stdout, stderr := runQASetupFixture(t, "--catalog", catalog, "--backend", "claude", "--provider", "p", "--model", strings.Repeat("m", 129), "--role", "adversarial-tester")
			if code != exitFailure || stdout != "" || !strings.HasPrefix(stderr, "error=setup_failed\n") {
				t.Errorf("invalid merge = %d stdout %q stderr %q", code, stdout, stderr)
			}
			if existing {
				if after := must(os.ReadFile(path)); !bytes.Equal(before, after) {
					t.Error("profile changed after invalid merge")
				}
			} else if _, err := os.Stat(filepath.Dir(path)); !os.IsNotExist(err) {
				t.Errorf("profile tree created after invalid merge: %v", err)
			}
		})
	}
}

func TestQASetupRefusesDanglingRoleBeforeProbeOrWrite(t *testing.T) {
	for _, backend := range []string{"claude", "pi"} {
		t.Run(backend, func(t *testing.T) {
			catalog := qaSetupCatalogFixture(t)
			for role, model := range map[string]string{"test-runner": "opus", "adversarial-tester": "sonnet"} {
				code, _, stderr := runQASetupFixture(t, "--catalog", catalog, "--backend", "claude", "--provider", "anthropic", "--model", model, "--role", role)
				if code != exitOK {
					t.Fatalf("seed role = %d %q", code, stderr)
				}
			}
			path := filepath.Join(catalog, "cortex", "qa-profiles.json")
			before := must(os.ReadFile(path))
			resolver := &refusingPi{}
			original := qaPiResolver
			qaPiResolver = resolver
			t.Cleanup(func() { qaPiResolver = original })
			stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
			args := []string{"qa", "setup", "--catalog", catalog, "--provider", "anthropic", "--model", "sonnet", "--backend", backend, "--role"}
			code := Run(context.Background(), args, stdout, stderr, nil)
			if code != exitUsage || stdout.Len() != 0 || stderr.String() != "error=invalid_arguments\n"+qaSetupUsageLine {
				t.Errorf("dangling role = %d stdout %q stderr %q", code, stdout.String(), stderr.String())
			}
			if resolver.calls != 0 {
				t.Errorf("probed runtime %d times", resolver.calls)
			}
			if after := must(os.ReadFile(path)); !bytes.Equal(before, after) {
				t.Errorf("profile changed after refusal:\n%s", after)
			}
		})
	}
}

// S3: without --role setup still rewrites every role identically.
func TestQASetupWithoutRoleRewritesAllRoles(t *testing.T) {
	catalog := qaSetupCatalogFixture(t)
	target := string(qarole.Catalog()[0].ID)
	if code, _, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "openai-codex", "--model", "gpt-5.6-terra", "--role", target); code != exitOK {
		t.Fatalf("role setup = %d %q", code, stderr)
	}
	code, stdout, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "openai-codex", "--model", "gpt-5.6-terra", "--effort", "low")
	if code != exitOK || stderr != "" || !strings.Contains(stdout, "(6 roles -> pi: openai-codex/gpt-5.6-terra effort=low)") {
		t.Fatalf("setup = %d stdout %q stderr %q", code, stdout, stderr)
	}
	routes := readQAProfileRoutes(t, catalog)
	if len(routes) != len(qarole.Catalog()) {
		t.Fatalf("routes = %+v", routes)
	}
	for role, byBackend := range routes {
		if byBackend["pi"] != (qaProfileRoute{Provider: "openai-codex", Model: "gpt-5.6-terra", Effort: "low"}) {
			t.Fatalf("role %s = %+v", role, byBackend)
		}
	}
}

// #325: the model_unavailable refusal names the requested pair, whether the
// model is absent or present under another provider, and the extension-free
// surface that produced the available list, without touching the profile.
func TestQASetupRefusalNamesRequestedPairAndSurface(t *testing.T) {
	catalog := qaSetupCatalogFixture(t)
	if code, _, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "openai-codex", "--model", "gpt-5.6-terra"); code != exitOK {
		t.Fatalf("seed setup = %d %q", code, stderr)
	}
	path := filepath.Join(catalog, "cortex", "qa-profiles.json")
	before := must(os.ReadFile(path))
	const available = "available models:\nexample-provider/example-model\nexample-provider/example-model-b\nexample-provider/example-model-c\nopenai-codex/gpt-5.6-terra\n"
	for _, testCase := range []struct {
		name, provider, model, pairStatus string
	}{
		{"absent pair", "openai-codex", "missing-model", "absent"},
		{"model under different provider", "example-provider", "gpt-5.6-terra", "present_but_different_provider"},
		{"escaped identity", "bad\nprovider", "bad\tmodel", "absent"},
	} {
		t.Run(testCase.name, func(t *testing.T) {
			code, stdout, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", testCase.provider, "--model", testCase.model)
			line := "requested_provider=" + sanitizeRouteIdentity(testCase.provider) + " requested_model=" + sanitizeRouteIdentity(testCase.model) + " requested_pair_status=" + testCase.pairStatus + " surface=pi_extension_free\n"
			want := "error=model_unavailable\n" + line + available + qaModelUnavailableNote()
			if code != exitFailure || stdout != "" || stderr != want {
				t.Fatalf("refusal = (%d, %q, %q), want (%d, %q, %q)", code, stdout, stderr, exitFailure, "", want)
			}
			for _, token := range []string{"--no-extensions", "models.json"} {
				if !strings.Contains(stderr, token) {
					t.Fatalf("stderr %q does not name %q", stderr, token)
				}
			}
			if after := must(os.ReadFile(path)); !bytes.Equal(before, after) {
				t.Fatalf("profile changed after refusal:\n%s", after)
			}
		})
	}
}

// TestQASetupRoleRefusesAProfileTheRunWouldReject pins issues #474 and #462:
// a file that is valid JSON but not a valid route profile is neither merged
// nor reported as written; the run would refuse it, so setup must too.
func TestQASetupRoleRefusesAProfileTheRunWouldReject(t *testing.T) {
	catalog := qaSetupCatalogFixture(t)
	path := filepath.Join(catalog, "cortex", "qa-profiles.json")
	invalid := []byte(`{"schemaVersion":2,"defaultProfile":"qa-fleet","profiles":{"qa-fleet":{"routes":{"requirements-analyst":{"pi":{"provider":"example-provider","model":"m","effort":"low"}}}}}}` + "\n")
	mustOK(os.MkdirAll(filepath.Dir(path), 0o700))
	mustOK(os.WriteFile(path, invalid, 0o600))
	code, stdout, stderr := runQASetupFixture(t, "--catalog", catalog, "--provider", "openai-codex", "--model", "gpt-5.6-terra", "--role", "requirements-analyst")
	if code == exitOK || strings.Contains(stdout, "written") {
		t.Fatalf("setup over an invalid profile = %d stdout %q stderr %q", code, stdout, stderr)
	}
	if after := must(os.ReadFile(path)); !bytes.Equal(invalid, after) {
		t.Fatalf("invalid profile was rewritten:\n%s", after)
	}
}
