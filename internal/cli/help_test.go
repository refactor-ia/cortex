package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

// TestSubcommandHelpPrintsUsage pins that an exact "<command> --help" prints
// its usage on stdout and exits 0 for the commands that refused it before.
func TestSubcommandHelpPrintsUsage(t *testing.T) {
	for name, args := range map[string][]string{
		"doctor":    {"doctor", "--help"},
		"uninstall": {"uninstall", "--help"},
		"qa setup":  {"qa", "setup", "--help"},
	} {
		stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
		if code := Run(context.Background(), args, stdout, stderr, certifiedRunner()); code != exitOK || !strings.HasPrefix(stdout.String(), "usage: ") || stderr.Len() != 0 {
			t.Fatalf("%s --help = (%d, %q, %q), want usage on stdout and exit 0", name, code, stdout.String(), stderr.String())
		}
	}
}
