package qapi

import (
	"bytes"
	"context"
	"crypto/sha256"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/refactor-ia/cortex/internal/qaadmission"
)

func TestCappedWriterFitsRealPiStreams(t *testing.T) {
	// Pi's --mode json event stream for a full adversarial answer reaches
	// ~2.1MB (issue #308): the report capture must hold it without
	// truncation, or a paid model answer is discarded.
	writer := cappedWriter{maximum: qaadmission.MaxStdoutBytes}
	payload := bytes.Repeat([]byte(`{"type":"message","text":"answer fragment"},`), 70000)
	if written, err := writer.Write(payload); written != len(payload) || err != nil {
		t.Fatalf("write = %d, %v", written, err)
	}
	if writer.truncated {
		t.Fatalf("stream of %d bytes truncated at bound %d", len(payload), qaadmission.MaxStdoutBytes)
	}
	if len(writer.bytes) != len(payload) {
		t.Fatalf("captured %d bytes, want %d", len(writer.bytes), len(payload))
	}
}

func TestCappedWriterAndMinimalEnvironment(t *testing.T) {
	writer := cappedWriter{maximum: 2}
	if written, err := writer.Write([]byte("abc")); written != 3 || err != nil || !writer.truncated || string(writer.bytes) != "ab" {
		t.Fatalf("capped write = %d, %v, %#v", written, err, writer)
	}

	t.Setenv("TMPDIR", "/synthetic/tmpdir")
	t.Setenv("TMP", "/synthetic/tmp")
	t.Setenv("TEMP", "/synthetic/temp")
	t.Setenv("PATH", "/synthetic/path")
	t.Setenv("HOME", "/synthetic/home")
	t.Setenv("PI_OFFLINE", "1")
	t.Setenv("USER", "synthetic-user")
	got := strings.Join(minimalEnvironment(), "\n")
	for _, expected := range []string{"LC_ALL=C", "LANG=C", "NO_COLOR=1", "TERM=dumb", "TMPDIR=/synthetic/tmpdir", "TMP=/synthetic/tmp", "TEMP=/synthetic/temp", "PATH=/synthetic/path", "HOME=/synthetic/home", "USER=synthetic-user"} {
		if !strings.Contains(got, expected) {
			t.Fatalf("minimal environment omitted %q: %q", expected, got)
		}
	}
	if strings.Contains(got, "PI_OFFLINE=") {
		t.Fatalf("minimal environment leaked ambient variables: %q", got)
	}
}

func TestMinimalEnvironmentPathPresence(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		present     bool
	}{{"present", "/fixture/bin:/other/bin", true}, {"empty", "", true}, {"unset", "", false}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("PATH", tc.value)
			if !tc.present {
				if err := os.Unsetenv("PATH"); err != nil {
					t.Fatal(err)
				}
			}
			count := 0
			for _, entry := range minimalEnvironment() {
				if strings.HasPrefix(entry, "PATH=") {
					count++
					if entry != "PATH="+tc.value {
						t.Fatalf("unexpected PATH: %q", entry)
					}
				}
			}
			if (count == 1) != tc.present || count > 1 {
				t.Fatalf("PATH entries=%d, present=%t", count, tc.present)
			}
		})
	}
}

// TestMinimalEnvironmentUserPresence pins the credential-resolution
// pass-through. USER is forwarded when the parent has it and is never
// synthesized when the parent does not, so the child sees the operator's own
// identity or no identity at all.
func TestMinimalEnvironmentUserPresence(t *testing.T) {
	for _, tc := range []struct {
		name, value string
		present     bool
	}{{"present", "fixture-operator", true}, {"empty", "", true}, {"unset", "", false}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Setenv("USER", tc.value)
			if !tc.present {
				if err := os.Unsetenv("USER"); err != nil {
					t.Fatal(err)
				}
			}
			count := 0
			for _, entry := range minimalEnvironment() {
				if strings.HasPrefix(entry, "USER=") {
					count++
					if entry != "USER="+tc.value {
						t.Fatalf("unexpected USER: %q", entry)
					}
				}
			}
			if (count == 1) != tc.present || count > 1 {
				t.Fatalf("USER entries=%d, present=%t", count, tc.present)
			}
		})
	}
}

func TestShebangEnvironmentVersionAndRun(t *testing.T) {
	if runtime.GOOS == "windows" || testing.Short() {
		t.Skip("Unix subprocess shebang fixture")
	}
	directory := t.TempDir()
	if err := os.Symlink("/bin/sh", filepath.Join(directory, "cortex-fixture-interpreter")); err != nil {
		t.Fatal(err)
	}
	script := filepath.Join(directory, "pi-fixture")
	program := "#!/usr/bin/env cortex-fixture-interpreter\n" +
		"[ \"$HOME\" = /synthetic/home ] || exit 9\n" +
		"[ -z \"${NODE_OPTIONS+x}${CORTEX_TEST_SECRET+x}\" ] || exit 9\n" +
		"case \"$1\" in\n--version) printf '0.85.1\\n';;\nrun) printf 'fixture-run-ok\\n';;\n*) exit 8;;\nesac\n"
	if err := os.WriteFile(script, []byte(program), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", directory)
	t.Setenv("HOME", "/synthetic/home")
	t.Setenv("NODE_OPTIONS", "--synthetic-forbidden-option")
	t.Setenv("CORTEX_TEST_SECRET", "must-not-reach-child")
	capture := runVersionCommand(context.Background(), script, directory)
	if version, valid := parseVersion(capture); !valid || version != PiSDKVersion {
		t.Fatalf("shebang version failed: %#v, stderr=%q", capture, capture.stderr)
	}
	invocation := Invocation{binary: script, cwd: directory, argv: []string{"run"}}
	facts := runOnce(context.Background(), invocation, []byte("fixture request"), 30*time.Second)
	if facts.invalid || facts.launchFailed || facts.timedOut || facts.exitNonZero || facts.waitFailed || facts.stdoutTruncated || facts.stderrTruncated || string(facts.stdout) != "fixture-run-ok\n" {
		t.Fatalf("shebang run failed: %#v, stderr=%q", facts, facts.stderr)
	}
	t.Setenv("PATH", t.TempDir())
	capture = runVersionCommand(context.Background(), script, directory)
	if _, valid := parseVersion(capture); valid || !capture.started || capture.exitCode == 0 {
		t.Fatalf("missing interpreter accepted: %#v", capture)
	}
	facts = runOnce(context.Background(), invocation, []byte("fixture request"), 30*time.Second)
	if !facts.exitNonZero || len(facts.stdout) != 0 {
		t.Fatalf("missing interpreter run accepted: %#v", facts)
	}
}

func TestRun(t *testing.T) {
	t.Setenv("PATH", "/synthetic/path")
	frame := []byte("framed request")
	for _, tc := range []struct {
		name     string
		scenario string
		check    func(t *testing.T, facts runFacts)
	}{
		{
			name:     "success uses one bound command with bounded stdin and environment",
			scenario: "success",
			check: func(t *testing.T, facts runFacts) {
				if facts.launchFailed || facts.timedOut || facts.exitNonZero || facts.waitFailed || facts.stdoutTruncated || facts.stderrTruncated {
					t.Fatalf("successful facts = %#v", facts)
				}
				if !strings.Contains(string(facts.stdout), "stdin="+sha256Text(frame)) || !strings.Contains(string(facts.stdout), "fixed=true path=true") {
					t.Fatalf("success stdout = %q", facts.stdout)
				}
			},
		},
		{
			name:     "nonzero exit is retained separately",
			scenario: "nonzero",
			check: func(t *testing.T, facts runFacts) {
				if !facts.exitNonZero || facts.launchFailed || facts.timedOut || facts.waitFailed || string(facts.stderr) != "nonzero=true\n" {
					t.Fatalf("nonzero facts = %#v", facts)
				}
			},
		},
		{
			name:     "silent success has no output",
			scenario: "silent",
			check: func(t *testing.T, facts runFacts) {
				if facts.launchFailed || facts.timedOut || facts.exitNonZero || facts.waitFailed || len(facts.stdout) != 0 || len(facts.stderr) != 0 {
					t.Fatalf("silent facts = %#v", facts)
				}
			},
		},
		{
			name:     "stdout and stderr are independently capped",
			scenario: "overflow",
			check: func(t *testing.T, facts runFacts) {
				if facts.launchFailed || facts.timedOut || facts.exitNonZero || facts.waitFailed || !facts.stdoutTruncated || !facts.stderrTruncated || len(facts.stdout) != qaadmission.MaxStdoutBytes || len(facts.stderr) != qaadmission.MaxStderrBytes {
					t.Fatalf("overflow facts = stdout=%d/%t stderr=%d/%t", len(facts.stdout), facts.stdoutTruncated, len(facts.stderr), facts.stderrTruncated)
				}
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := runOnce(context.Background(), testInvocation(t, tc.scenario), frame, 30*time.Second)
			tc.check(t, facts)
		})
	}
}

func TestRunRejectsInvalidInputBeforeStart(t *testing.T) {
	for _, tc := range []struct {
		name       string
		invocation Invocation
		frame      []byte
		timeout    time.Duration
	}{
		{"zero invocation", Invocation{}, []byte("frame"), 30 * time.Second},
		{"empty frame", testInvocation(t, "success"), nil, 30 * time.Second},
		{"oversized frame", testInvocation(t, "success"), bytes.Repeat([]byte("x"), qaadmission.MaxRequestBytes+1), 30 * time.Second},
		{"too short timeout", testInvocation(t, "success"), []byte("frame"), 29 * time.Second},
		{"too long timeout", testInvocation(t, "success"), []byte("frame"), 3601 * time.Second},
		{"Claude empty frame", Invocation{binary: "/runtime/claude", cwd: "/workspace", argv: claudeArgv()}, nil, 30 * time.Second},
		{"Claude oversized frame", Invocation{binary: "/runtime/claude", cwd: "/workspace", argv: claudeArgv()}, bytes.Repeat([]byte("x"), qaadmission.MaxRequestBytes+1), 30 * time.Second},
		{"Claude too short timeout", Invocation{binary: "/runtime/claude", cwd: "/workspace", argv: claudeArgv()}, []byte("frame"), 29 * time.Second},
		{"Claude too long timeout", Invocation{binary: "/runtime/claude", cwd: "/workspace", argv: claudeArgv()}, []byte("frame"), 3601 * time.Second},
	} {
		t.Run(tc.name, func(t *testing.T) {
			facts := runOnce(context.Background(), tc.invocation, tc.frame, tc.timeout)
			if !facts.invalid || facts.launchFailed || facts.timedOut || facts.exitNonZero || facts.waitFailed {
				t.Fatalf("invalid input facts = %#v", facts)
			}
		})
	}
}

func TestRunPreservesNULStdin(t *testing.T) {
	t.Setenv("PATH", "/synthetic/path")
	invocation := testInvocation(t, "success")
	canonicalCWD, err := filepath.EvalSymlinks(invocation.cwd)
	if err != nil {
		t.Fatal(err)
	}
	invocation.cwd = canonicalCWD
	frame := []byte("bounded\x00stdin")
	before := bytes.Clone(frame)
	facts := runOnce(context.Background(), invocation, frame, 30*time.Second)
	want := fmt.Sprintf("stdin=%s cwd=%s fixed=true path=true\n", sha256Text(frame), sha256Text([]byte(invocation.cwd)))
	if facts.invalid || facts.launchFailed || facts.timedOut || facts.exitNonZero || facts.waitFailed || facts.stdoutTruncated || facts.stderrTruncated || string(facts.stdout) != want || len(facts.stderr) != 0 || !bytes.Equal(frame, before) {
		t.Fatalf("stdin was not preserved: stdout=%q stderr=%q facts=%#v", facts.stdout, facts.stderr, facts)
	}
}

// Only the complete fixed Claude vector may carry an empty argument. Every
// near-match and every generic/Pi/OpenCode empty or NUL stays pre-launch invalid.
func TestRunRejectsEmptyAndNULArgvBeforeStart(t *testing.T) {
	invocation := testInvocation(t, "success")
	marker := filepath.Join(invocation.cwd, "launch-marker")
	if err := os.WriteFile(marker, []byte("unchanged\n"), 0600); err != nil {
		t.Fatal(err)
	}
	cases := [][]string{
		nil, {""}, {"--tools", ""}, {"--model", ""},
		{"run", "--format", "json", "-m", ""},
		append(claudeArgv(), "extra"), append(claudeArgv(), ""), claudeArgv()[1:],
	}
	for index, argument := range claudeArgv() {
		if argument != "" {
			argv := slices.Clone(claudeArgv())
			argv[index] = "changed"
			cases = append(cases, argv)
		}
		for _, invalid := range []string{"", "nul\x00byte"} {
			argv := slices.Clone(claudeArgv())
			if argv[index] == invalid {
				continue
			}
			argv[index] = invalid
			cases = append(cases, argv)
		}
	}
	for _, invalid := range []string{"", "nul\x00byte"} {
		argv := invocation.Argv()
		cases = append(cases, append(argv, invalid))
	}
	for index, argv := range cases {
		t.Run(fmt.Sprint(index), func(t *testing.T) {
			candidate := invocation
			candidate.argv = argv
			facts := runOnce(context.Background(), candidate, []byte("frame"), 30*time.Second)
			if !facts.invalid || facts.launchFailed || facts.timedOut || facts.exitNonZero || facts.waitFailed || facts.stdoutTruncated || facts.stderrTruncated || len(facts.stdout) != 0 || len(facts.stderr) != 0 {
				t.Fatalf("rejected argv facts = %#v", facts)
			}
			if got, err := os.ReadFile(marker); err != nil || string(got) != "unchanged\n" {
				t.Fatalf("rejected argv changed launch counter: %q, %v", got, err)
			}
		})
	}
	for _, path := range []string{"relative", "", "/nul\x00path"} {
		for _, field := range []string{"binary", "cwd"} {
			candidate := invocation
			candidate.argv = claudeArgv()
			if field == "binary" {
				candidate.binary = path
			} else {
				candidate.cwd = path
			}
			if facts := runOnce(context.Background(), candidate, []byte("frame"), 30*time.Second); !facts.invalid || len(facts.stdout) != 0 || len(facts.stderr) != 0 {
				t.Fatalf("invalid %s accepted: %#v", field, facts)
			}
		}
	}
}

func TestRunWaitDelayReportsUndrainedDescendantPipe(t *testing.T) {
	started := time.Now()
	facts := runOnce(context.Background(), testInvocation(t, "descendant"), []byte("frame"), 30*time.Second)
	elapsed := time.Since(started)
	if !facts.waitFailed || facts.launchFailed || facts.timedOut || facts.exitNonZero || elapsed < pipeWaitDelay || elapsed > 3*time.Second {
		t.Fatalf("wait-delay facts = %#v after %s", facts, elapsed)
	}
}

func TestRunStartFailureAndParentDeadline(t *testing.T) {
	t.Run("start failure", func(t *testing.T) {
		invocation := testInvocation(t, "success")
		invocation.binary = filepath.Join(t.TempDir(), "missing")
		facts := runOnce(context.Background(), invocation, []byte("frame"), 30*time.Second)
		if !facts.launchFailed || facts.timedOut || facts.exitNonZero || facts.waitFailed {
			t.Fatalf("start failure facts = %#v", facts)
		}
	})
	t.Run("parent deadline does not wait for configured timeout", func(t *testing.T) {
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		defer cancel()
		started := time.Now()
		facts := runOnce(ctx, testInvocation(t, "block"), []byte("frame"), 30*time.Second)
		if !facts.timedOut || facts.launchFailed || time.Since(started) > time.Second {
			t.Fatalf("deadline facts = %#v after %s", facts, time.Since(started))
		}
	})
	t.Run("parent deadline expired before launch", func(t *testing.T) {
		// A slow runner can lose the race between the parent deadline and
		// process start (#489). An already-expired deadline must still report
		// timedOut: the deadline was honoured, and the launch failure is only
		// the context cancellation, not a broken invocation.
		ctx, cancel := context.WithTimeout(context.Background(), 50*time.Millisecond)
		time.Sleep(60 * time.Millisecond)
		facts := runOnce(ctx, testInvocation(t, "block"), []byte("frame"), 30*time.Second)
		defer cancel()
		if !facts.timedOut || facts.launchFailed {
			t.Fatalf("expired-deadline facts = %#v", facts)
		}
	})
}

func testInvocation(t *testing.T, scenario string) Invocation {
	t.Helper()
	binary, err := filepath.Abs(os.Args[0])
	if err != nil {
		t.Fatal(err)
	}
	return Invocation{
		binary: binary,
		cwd:    t.TempDir(),
		argv:   []string{"-test.run=^TestRunHelper$", "--", "qapi-run-helper", scenario},
	}
}

func TestRunHelper(t *testing.T) {
	index := 0
	for ; index < len(os.Args) && os.Args[index] != "qapi-run-helper"; index++ {
	}
	if index == len(os.Args) || index+1 == len(os.Args) {
		return
	}
	switch os.Args[index+1] {
	case "success":
		if err := os.WriteFile("launch-marker", []byte("launched\n"), 0600); err != nil {
			os.Exit(2)
		}
		input, err := io.ReadAll(os.Stdin)
		if err != nil {
			os.Exit(2)
		}
		cwd, err := os.Getwd()
		if err != nil {
			os.Exit(2)
		}
		fmt.Printf("stdin=%x cwd=%x fixed=%t path=%t\n", sha256.Sum256(input), sha256.Sum256([]byte(cwd)), fixedEnvironment(), os.Getenv("PATH") == "/synthetic/path")
	case "nonzero":
		fmt.Fprintln(os.Stderr, "nonzero=true")
		os.Exit(7)
	case "silent":
	case "overflow":
		_, _ = os.Stdout.Write(bytes.Repeat([]byte("o"), qaadmission.MaxStdoutBytes+1))
		_, _ = os.Stderr.Write(bytes.Repeat([]byte("e"), qaadmission.MaxStderrBytes+1))
	case "block":
		time.Sleep(10 * time.Second)
	case "descendant":
		child := exec.Command(os.Args[0], "-test.run=^TestRunHelper$", "--", "qapi-run-helper", "child-sleep")
		child.Stdout = os.Stdout
		child.Stderr = os.Stderr
		if child.Start() != nil {
			os.Exit(2)
		}
	case "child-sleep":
		time.Sleep(2 * time.Second)
	default:
		os.Exit(2)
	}
	os.Exit(0)
}

func fixedEnvironment() bool {
	return os.Getenv("LC_ALL") == "C" && os.Getenv("LANG") == "C" && os.Getenv("NO_COLOR") == "1" && os.Getenv("TERM") == "dumb"
}

func sha256Text(value []byte) string {
	return fmt.Sprintf("%x", sha256.Sum256(value))
}
