package cli

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/refactor-ia/cortex/internal/builtinassets"
	"github.com/refactor-ia/cortex/internal/catalog"
	"github.com/refactor-ia/cortex/internal/installcoord"
	"github.com/refactor-ia/cortex/internal/installobserve"
	"github.com/refactor-ia/cortex/internal/installplan"
	"github.com/refactor-ia/cortex/internal/installstate"
	"github.com/refactor-ia/cortex/internal/installtxn"
	"github.com/refactor-ia/cortex/internal/projection"
	"github.com/refactor-ia/cortex/internal/releasecatalog"
	"github.com/refactor-ia/cortex/internal/runtimecompat"
	"github.com/refactor-ia/cortex/internal/runtimematrix"
	"github.com/refactor-ia/cortex/internal/runtimeprobe"
	"github.com/refactor-ia/cortex/internal/skilldest"
	"github.com/refactor-ia/cortex/internal/skillroot"
)

type installDependencies struct {
	policy        runtimecompat.Policy
	home          func() (string, error)
	resolveRoot   func(skilldest.Plan) (skillroot.Plan, error)
	observe       func(installplan.Plan, installobserve.Options) (installobserve.FilesystemObservation, error)
	applyGroup    func([]installtxn.GroupRequest, string, string) (installtxn.GroupResult, error)
	backupName    func() (string, error)
	buildRequests func([]runtimematrix.Observation, installDependencies) ([]installtxn.GroupRequest, []projection.RuntimeResult, error)
}

func defaultInstallDependencies() installDependencies {
	return installDependencies{
		policy:        runtimecompat.BuiltInPolicy(),
		home:          os.UserHomeDir,
		resolveRoot:   skillroot.ResolveSystem,
		observe:       installobserve.Observe,
		applyGroup:    installtxn.ApplyGroup,
		backupName:    nextInstallBackupName,
		buildRequests: buildInstallRequests,
	}
}

func runWithInstallDependencies(ctx context.Context, args []string, stdout, stderr io.Writer, runner runtimeprobe.Runner, deps installDependencies) int {
	return runWithDependencies(ctx, args, stdout, stderr, runner, deps, defaultUninstallDependencies())
}

// runInstallCommand dispatches the probed install and the directory projection
// mode (issue #341). The directory mode takes no runtime observation: the
// caller names an absolute, existing directory and the transaction applies
// inside it with the same guarantees as a probed install. A probed install may
// instead name one Hermes profile (--hermes-profile, issue #303): the profile
// only changes the Hermes root; every other runtime ignores it.
const installHelp = "usage: cortex install [--target-dir <dir> | --hermes-profile <name>]\n" +
	"\n" +
	"Configure every compatible present runtime, or project the catalog as plain SKILL.md files into an existing directory.\n" +
	"--target-dir <dir> selects directory projection into an existing directory.\n" +
	"--hermes-profile <name> is Hermes-only and selects one named Hermes profile root; the name must not be empty.\n" +
	"--target-dir and --hermes-profile are mutually exclusive.\n"

func runInstallCommand(ctx context.Context, args []string, stdout, stderr io.Writer, runner runtimeprobe.Runner, deps installDependencies) int {
	if len(args) == 2 && args[0] == "install" && args[1] == "--help" {
		return writeHelp(stdout, stderr, installHelp)
	}
	target, targetSet, profile, err := parseInstallArgs(args[1:])
	if err != nil {
		writeError(stderr, "invalid_command")
		return exitUsage
	}
	// A given --target-dir selects the directory mode even when its value is
	// empty, so the target check refuses it rather than the probed install.
	if targetSet {
		if profile != "" {
			writeError(stderr, "invalid_command")
			return exitUsage
		}
		return runDirectoryInstall(stdout, stderr, target, deps)
	}
	if profile != "" {
		deps.resolveRoot = hermesProfileResolver(profile, deps.home)
	}
	return runInstall(ctx, stdout, stderr, runner, args[0], deps)
}

// parseInstallArgs accepts at most one --target-dir <path> and at most one
// --hermes-profile <name> after the install command; install takes no other
// flags. A missing --target-dir value is an error so an unset shell variable
// never becomes the probed install.
func parseInstallArgs(args []string) (string, bool, string, error) {
	target, profile, targetSet := "", "", false
	for index := 0; index < len(args); index++ {
		argument := args[index]
		if strings.HasPrefix(argument, "--target-dir=") {
			if targetSet {
				return "", false, "", errors.New("duplicate --target-dir")
			}
			target, targetSet = strings.TrimPrefix(argument, "--target-dir="), true
		} else if argument == "--target-dir" {
			if targetSet || index+1 >= len(args) {
				return "", false, "", errors.New("missing --target-dir value")
			}
			target, args, targetSet = args[index+1], args[index+2:], true
			index--
		} else if strings.HasPrefix(argument, "--hermes-profile=") {
			if profile != "" {
				return "", false, "", errors.New("duplicate --hermes-profile")
			}
			profile = strings.TrimPrefix(argument, "--hermes-profile=")
			if profile == "" {
				return "", false, "", errors.New("missing --hermes-profile value")
			}
		} else if argument == "--hermes-profile" {
			if profile != "" || index+1 >= len(args) || args[index+1] == "" || args[index+1] == "--target-dir" {
				return "", false, "", errors.New("missing --hermes-profile value")
			}
			profile = args[index+1]
			index++
		} else {
			return "", false, "", errors.New("unknown install argument")
		}
		if targetSet && profile != "" {
			return "", false, "", errors.New("--target-dir and --hermes-profile are mutually exclusive")
		}
	}
	// Path validity (absolute, clean, existing) is refused by
	// runDirectoryInstall as invalid_target so every malformed path shares
	// one explicit diagnostic.
	return target, targetSet, profile, nil
}

// hermesProfileResolver resolves roots with one explicit Hermes profile name.
// The profile only changes the Hermes root; every other runtime ignores it.
func hermesProfileResolver(profile string, home func() (string, error)) func(skilldest.Plan) (skillroot.Plan, error) {
	return func(symbolic skilldest.Plan) (skillroot.Plan, error) {
		homeDir, err := home()
		if err != nil {
			return skillroot.Plan{}, err
		}
		return skillroot.Resolve(symbolic, skillroot.Inputs{Home: homeDir, PiCodingAgentDir: os.Getenv("PI_CODING_AGENT_DIR"), ClaudeConfigDir: os.Getenv("CLAUDE_CONFIG_DIR"), HermesProfile: profile})
	}
}

// validTargetDir is the one path check shared by every command that consumes
// --target-dir (issue #372): a target must be absolute and clean, so a relative
// path never resolves against the caller's working directory.
func validTargetDir(target string) bool {
	return filepath.IsAbs(target) && target == filepath.Clean(target)
}

// usableTargetDir is the install and update target check: a valid path that
// names an existing directory. The path check runs first so a relative path is
// never stat'ed against the caller's working directory.
func usableTargetDir(target string) bool {
	return validTargetDir(target) && existingDirectory(target)
}

// runDirectoryInstall projects the catalog into the caller-owned directory.
// The backup root stays under the user home like every other install: backups
// are a Cortex ownership artifact, and writing them inside the target would
// make the projected tree depend on transaction internals.
func runDirectoryInstall(stdout, stderr io.Writer, target string, deps installDependencies) int {
	// Refuse malformed paths before any stat or composition work so every
	// malformed target shares the one explicit invalid_target diagnostic
	// (issue #367): a relative path that exists on disk would otherwise pass
	// the stat check below and surface as install_composition_failed.
	if !usableTargetDir(target) {
		writeError(stderr, "invalid_target")
		return exitUsage
	}
	requests, results, err := buildDirectoryRequests(target, deps)
	if err != nil {
		writeError(stderr, "install_composition_failed")
		return exitFailure
	}
	if len(requests) == 0 {
		return writeInstallResult(stdout, stderr, "install", "status=not_applied reason=projection_unrepresentable touch=denied", "", results, false, installtxn.Counts{}, exitUnknown)
	}
	home, err := deps.home()
	if err != nil || !existingDirectory(home) {
		writeError(stderr, "install_composition_failed")
		return exitFailure
	}
	backupName, err := deps.backupName()
	if err != nil || !validInstallBackupName(backupName) {
		writeError(stderr, "install_composition_failed")
		return exitFailure
	}
	group, err := deps.applyGroup(requests, home, backupName)
	if err != nil {
		reason, code := installFailureReason(err)
		status := "status=not_applied reason=" + reason + " touch=denied"
		if paths := installConflictPaths(requests, err); paths != "" {
			status += " conflict_paths=" + paths
		}
		return writeInstallResult(stdout, stderr, "install", status, "", results, false, installtxn.Counts{}, code)
	}
	return writeInstallResult(stdout, stderr, "install", "status=completed touch=applied", "", results, true, group.Counts(), exitOK)
}

// buildDirectoryRequests is the directory-mode counterpart of
// buildInstallRequests: the same single-implementation candidate pipeline,
// resolved into the caller-owned root.
func buildDirectoryRequests(target string, deps installDependencies) ([]installtxn.GroupRequest, []projection.RuntimeResult, error) {
	snapshot, err := builtinassets.Snapshot()
	if err != nil {
		return nil, nil, err
	}
	candidates, final, err := installcoord.BuildCandidates(installcoord.CandidateRequest{
		Snapshot:        snapshot,
		DirectoryTarget: true,
		// The embedded catalog must be one this build was compiled to ship.
		Admit: func(candidate catalog.CatalogSnapshot) error {
			_, err := releasecatalog.BuiltInSource().ResolveSnapshot(candidate)
			return err
		},
		ResolveRoot: func(symbolic skilldest.Plan) (skillroot.Plan, error) {
			return skillroot.ResolveIntoDirectory(symbolic, target)
		},
	})
	if err != nil {
		return nil, nil, err
	}
	cwd, err := canonicalWorkingDirectory()
	if err != nil {
		return nil, nil, err
	}
	requests := make([]installtxn.GroupRequest, 0, len(candidates))
	for _, candidate := range candidates {
		observation, err := deps.observe(candidate.Plan, installobserve.DefaultOptions())
		if err != nil {
			return nil, nil, err
		}
		requests = append(requests, installtxn.GroupRequest{Plan: candidate.Plan, Observation: observation, CWD: cwd})
	}
	return requests, final.Results(), nil
}

func runInstall(ctx context.Context, stdout, stderr io.Writer, runner runtimeprobe.Runner, operation string, deps installDependencies) int {
	reports, err := probe(ctx, runner)
	if err != nil {
		writeError(stderr, "probe_failed")
		return exitFailure
	}
	observations, err := deps.policy.Evaluate(reports)
	if err != nil {
		writeError(stderr, "install_composition_failed")
		return exitFailure
	}
	matrix, err := runtimematrix.Decide(observations)
	if err != nil {
		writeError(stderr, "install_composition_failed")
		return exitFailure
	}
	if !matrix.HasCompatible {
		status := "status=not_applied reason=compatibility_uncertified touch=denied"
		return writeInstallResult(stdout, stderr, operation, status, "", installResults(matrix.Decisions), false, installtxn.Counts{}, exitUnknown)
	}
	warning := uncertifiedAdmissionWarning(matrix)
	requests, results, err := deps.buildRequests(observations, deps)
	if err != nil {
		writeError(stderr, "install_composition_failed")
		return exitFailure
	}
	if len(requests) == 0 {
		return writeInstallResult(stdout, stderr, operation, "status=not_applied reason=projection_unrepresentable touch=denied", "", results, false, installtxn.Counts{}, exitUnknown)
	}
	home, err := deps.home()
	if err != nil || !existingDirectory(home) {
		writeError(stderr, "install_composition_failed")
		return exitFailure
	}
	backupName, err := deps.backupName()
	if err != nil || !validInstallBackupName(backupName) {
		writeError(stderr, "install_composition_failed")
		return exitFailure
	}
	group, err := deps.applyGroup(requests, home, backupName)
	if err != nil {
		reason, code := installFailureReason(err)
		status := "status=not_applied reason=" + reason + " touch=denied"
		if paths := installConflictPaths(requests, err); paths != "" {
			status += " conflict_paths=" + paths
		}
		return writeInstallResult(stdout, stderr, operation, status, "", results, false, installtxn.Counts{}, code)
	}
	return writeInstallResult(stdout, stderr, operation, "status=completed touch=applied", warning, results, true, group.Counts(), exitOK)
}

// installConflictPaths renders the conflicting logical assets as runtime-relative
// paths for the operator diagnostic (issue #373). Output is deduplicated and
// sorted by the transaction layer.
func installConflictPaths(requests []installtxn.GroupRequest, err error) string {
	var conflict *installtxn.ConflictError
	if !errors.As(err, &conflict) || len(conflict.LogicalIDs) == 0 {
		return ""
	}
	plans := make([]installplan.Plan, 0, len(requests))
	for _, request := range requests {
		plans = append(plans, request.Plan)
	}
	return conflictRelativePaths(plans, conflict.LogicalIDs)
}

// conflictRelativePaths maps conflicting LogicalIDs to the runtime-relative
// paths their plans compose, preserving the given order and dropping
// duplicates. LogicalIDs without a file in the plans (the state artifact) are
// omitted, so every caller renders the same conflict_paths representation.
func conflictRelativePaths(plans []installplan.Plan, logicalIDs []string) string {
	relative := make(map[string]string)
	for _, plan := range plans {
		for _, file := range plan.Files() {
			relative[file.LogicalID()] = file.RelativePath()
		}
	}
	paths := make([]string, 0, len(logicalIDs))
	seen := make(map[string]bool, len(logicalIDs))
	for _, id := range logicalIDs {
		path, ok := relative[id]
		if !ok || seen[path] {
			continue
		}
		seen[path] = true
		paths = append(paths, path)
	}
	return strings.Join(paths, ",")
}

// installFailureReason maps a grouped-transaction failure to the operator reason
// and exit code. Fail-closed refusals name their cause and remedy instead of the
// opaque transaction_failed (issue #281).
func installFailureReason(err error) (string, int) {
	var unsupported *installobserve.UnsupportedPriorStateError
	if errors.As(err, &unsupported) {
		return fmt.Sprintf("install_state_schema_unsupported prior_schema=%d supported="+installobserve.SupportedPriorSchemas, unsupported.PriorSchema), exitConflict
	}
	if errors.Is(err, installtxn.ErrConflict) {
		return "ownership_conflict", exitConflict
	}
	return "transaction_failed", exitTransaction
}

// uncertifiedAdmissionWarning discloses how many uncertified runtimes the
// transaction admitted without ever reporting an observed version.
func uncertifiedAdmissionWarning(matrix runtimematrix.Matrix) string {
	admitted := 0
	for _, decision := range matrix.Decisions {
		if decision.Outcome == runtimematrix.OutcomePresentUncertified && decision.IncludeInTransaction {
			admitted++
		}
	}
	if admitted == 0 {
		return ""
	}
	return " warning=uncertified_admission runtimes=" + strconv.Itoa(admitted) + " certification=not_certified"
}

func installResults(decisions []runtimematrix.Decision) []projection.RuntimeResult {
	results := make([]projection.RuntimeResult, len(decisions))
	for index, decision := range decisions {
		results[index] = projection.RuntimeResult{ID: decision.ID, Outcome: decision.Outcome, Action: decision.Action, IncludeInTransaction: decision.IncludeInTransaction, TouchAllowed: decision.TouchAllowed}
	}
	return results
}

func buildInstallRequests(observations []runtimematrix.Observation, deps installDependencies) ([]installtxn.GroupRequest, []projection.RuntimeResult, error) {
	snapshot, err := builtinassets.Snapshot()
	if err != nil {
		return nil, nil, err
	}
	candidates, final, err := installcoord.BuildCandidates(installcoord.CandidateRequest{
		Snapshot:     snapshot,
		Observations: observations,
		// The embedded catalog must be one this build was compiled to ship.
		Admit: func(candidate catalog.CatalogSnapshot) error {
			_, err := releasecatalog.BuiltInSource().ResolveSnapshot(candidate)
			return err
		},
		ResolveRoot: deps.resolveRoot,
		Actors:      bindPiActors,
		// An installation ID names an installation, not one command run, so the
		// identity already recorded at the resolved root is reused and a new one
		// is minted only when that root carries no valid actor-aware state.
		InstallationID: installcoord.ReuseInstallationID(installstate.DefaultInstallationIDGenerator()),
	})
	if err != nil {
		return nil, nil, err
	}
	// An actor-aware candidate is admitted against the shadows visible from the
	// process working directory, so the group carries it for every request.
	cwd, err := canonicalWorkingDirectory()
	if err != nil {
		return nil, nil, err
	}
	requests := make([]installtxn.GroupRequest, 0, len(candidates))
	for _, candidate := range candidates {
		observation, err := deps.observe(candidate.Plan, installobserve.DefaultOptions())
		if err != nil {
			return nil, nil, err
		}
		requests = append(requests, installtxn.GroupRequest{Plan: candidate.Plan, Observation: observation, CWD: cwd})
	}
	return requests, final.Results(), nil
}

func writeInstallResult(stdout, stderr io.Writer, operation, status, warning string, results []projection.RuntimeResult, applied bool, counts installtxn.Counts, code int) int {
	var output strings.Builder
	output.WriteString("operation=")
	output.WriteString(operation)
	output.WriteByte(' ')
	output.WriteString(status)
	if applied {
		output.WriteString(" create=")
		output.WriteString(strconv.Itoa(counts.Create))
		output.WriteString(" replace=")
		output.WriteString(strconv.Itoa(counts.Replace))
		output.WriteString(" remove=")
		output.WriteString(strconv.Itoa(counts.Remove))
		output.WriteString(" unchanged=")
		output.WriteString(strconv.Itoa(counts.Unchanged))
		output.WriteString(" preserve=")
		output.WriteString(strconv.Itoa(counts.Preserve))
	}
	output.WriteString(warning)
	output.WriteByte('\n')
	for _, result := range results {
		output.WriteString(installRuntimeLine(result.ID, result.Outcome, result.Action, applied && result.TouchAllowed))
	}
	if _, err := io.WriteString(stdout, output.String()); err != nil {
		writeError(stderr, "output_failed")
		return exitFailure
	}
	return code
}

func installRuntimeLine(id runtimematrix.RuntimeID, outcome runtimematrix.Outcome, action runtimematrix.Action, applied bool) string {
	line := "runtime=" + string(id)
	switch outcome {
	case runtimematrix.OutcomeAbsent:
		line += " presence=absent"
	case runtimematrix.OutcomeKnownIncompatible:
		line += " presence=present compatibility=incompatible"
	case runtimematrix.OutcomePresentCompatible:
		line += " presence=present compatibility=compatible"
	case runtimematrix.OutcomePresentUncertified:
		line += " presence=present compatibility=uncertified"
	default:
		line += " presence=present compatibility=unknown"
	}
	line += " action=" + string(action) + " touch=denied\n"
	if applied {
		line = strings.TrimSuffix(line, "denied\n") + "applied\n"
	}
	return line
}

func nextInstallBackupName() (string, error) {
	bytes := make([]byte, 16)
	if _, err := io.ReadFull(rand.Reader, bytes); err != nil {
		return "", err
	}
	return ".cortex-backup-" + hex.EncodeToString(bytes), nil
}

func validInstallBackupName(name string) bool {
	if filepath.Base(name) != name || len(name) != len(".cortex-backup-")+32 || !strings.HasPrefix(name, ".cortex-backup-") || name != strings.ToLower(name) {
		return false
	}
	_, err := hex.DecodeString(strings.TrimPrefix(name, ".cortex-backup-"))
	return err == nil
}

func existingDirectory(path string) bool {
	info, err := os.Stat(path)
	return err == nil && info.IsDir()
}
