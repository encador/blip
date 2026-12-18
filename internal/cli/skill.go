package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/pflag"
)

const (
	codeSkillConflict = "skill_conflict"
	codeSkillIO       = "skill_io"

	reasonClaudeNotFound = "claude not found on PATH"
)

// skillWrapper is the portable Agent Skills wrapper installed identically at
// both destinations. Its single description covers web search and reading
// named web resources.
const skillWrapper = "---\n" +
	"name: blip\n" +
	"description: Search the web and read named web resources with Blip.\n" +
	"---\n" +
	"\n" +
	"Run `blip skill show` and read its output in full before using Blip for a task. " +
	"Do not pipe it into `head`, `tail`, or any other filter or reducer. " +
	"If your tool truncates the output, capture it and read the complete output before continuing.\n"

const skillGuide = "" +
	"# Using Blip\n\n" +
	"Blip gives agents web access through one short-lived CLI command. Search first, choose the result you need, then read the named page in bounded form.\n\n" +
	"## Search\n\n" +
	"Run a search and inspect the JSON results on stdout. For example:\n\n" +
	"    blip search golang context cancellation\n\n" +
	"Shell quoting is fine: `blip search \"two words\"` passes the words without quote characters. " +
	"Literal double quotes are rejected, including `blip search '\"two words\"'`; do not use `site:` or literal double quotes in search queries.\n\n" +
	"Review the returned results (title, url, snippet, truncated) and choose the result that answers the task before reading it. " +
	"Read the URL you chose, not a guessed one.\n\n" +
	"## Read\n\n" +
	"Read each named URL with a bounded call. The examples use `https://example.com/article` as an illustrative URL; substitute the URL returned by search.\n\n" +
	"    blip read --max-chars 8000 https://example.com/article\n\n" +
	"`--max-chars` is a per-URL content budget measured in runes, not a JSON size limit; the full JSON array can be larger. " +
	"Check `truncated` in the result; true means the selected content was cut by the cap.\n\n" +
	"Check `final_url` on entries that produced content to confirm the actual URL reached after redirects; failed entries have an `error` object.\n\n" +
	"To find the right part of a long page, run an outline first, then fetch one section by its id or quoted heading. " +
	"Use `--links` separately from the other views. For example:\n\n" +
	"    blip read --outline --max-chars 8000 https://example.com/article\n" +
	"    blip read --section \"Example Heading\" --max-chars 8000 https://example.com/article\n" +
	"    blip read --links --max-chars 8000 https://example.com/article\n\n" +
	"The `--outline`, `--section`, and `--links` views are mutually exclusive, so do not combine them in one call.\n\n" +
	"Every successful body result carries `full_chars` beside `chars`: full_chars counts runes in the complete selected body before the cap, and chars counts emitted runes including any omission markers. " +
	"For a default read, rerun with `--max-chars` set to `full_chars`; that cap returns the complete, unchanged content. " +
	"A section result counts only its matched sections in document order without duplicates, and --section needs extra budget for metadata, so allow room above full_chars for the section entries.\n\n" +
	"## Streams and failures\n\n" +
	"JSON results go to stdout. A bad argument fails the whole call at exit 2 before any request, with empty stdout and a single-line JSON error object on stderr. " +
	"Preserve and report Blip's process exit status: do not pipe the command into `head`, `tail`, `wc`, or any other filter or reducer, because a pipeline reports the last stage's status instead of Blip's.\n\n" +
	"After argument validation, a single-URL read distinguishes success and failure: one successful URL returns a one-element JSON array on stdout, including array-only outline or links results and marker-only section results; one failed URL leaves stdout empty and writes a JSON error to stderr with its specific exit status (2, 3, 4 or 5). " +
	"Multiple URLs return a JSON array on stdout in input order, one entry per URL; every URL is processed even if some fail, and failed entries carry their `error` object inline in the array rather than on stderr, with code and message matching the single-URL stderr error. " +
	"Check error.code on each failed entry. " +
	"exit 0 if any URL succeeds, so check each result's error object even at exit 0; another URL may have failed. " +
	"exit 7 if all URLs fail.\n\n" +
	"Run `blip search --help` and `blip read --help` for flags, exit codes, target rules, and exact proxy rules.\n"

const helpSkillShow = `Usage:
  blip skill show [--help]

Print the agent guide for using Blip to search and read web resources.

Flags:
  --help          show this help
`

const helpSkillInstall = `Usage:
  blip skill install [--help]

Install the portable Blip skill wrapper for the shared agent skill
directory and, when claude is on PATH, the Claude skill directory.

Flags:
  --help          show this help

Other destinations may already have succeeded when another path fails;
retrying is safe and not destructive, and it never truncates or replaces an
existing wrapper.
`

const helpSkillRemove = `Usage:
  blip skill remove [--help]

Remove an identical Blip skill wrapper from both skill destinations,
regardless of whether claude is on PATH; directories and other files
are left untouched.

Flags:
  --help          show this help

Other destinations may already have succeeded before a failure on
another path; retrying is safe and not destructive, and it only removes an
identical wrapper.
`

type skillOutcome struct {
	Path   string `json:"path"`
	Status string `json:"status"`
	Reason string `json:"reason,omitempty"`
}

type skillPayload struct {
	Paths []skillOutcome `json:"paths"`
}

type skillFailure struct {
	code   string
	detail string
}

type skillPathResult struct {
	outcome skillOutcome
	failure *skillFailure
}

func failedSkillPath(path, code, detail string) skillPathResult {
	return skillPathResult{
		outcome: skillOutcome{Path: path},
		failure: &skillFailure{code: code, detail: detail},
	}
}

func completedSkillPath(path, status string) skillPathResult {
	return skillPathResult{outcome: skillOutcome{Path: path, Status: status}}
}

func skillMenu(color bool) string {
	var b strings.Builder
	b.WriteString("Usage:\n")
	b.WriteString("  blip skill [subcommand]\n\n")
	b.WriteString("Commands:\n")
	b.WriteString(menuLine("show", "print the agent guide", color))
	b.WriteString(menuLine("install", "install the skill wrapper for supported agents", color))
	b.WriteString(menuLine("remove", "remove an installed skill wrapper", color))
	b.WriteString("\nRun 'blip skill <subcommand> --help' for details.\n")
	return b.String()
}

func skillLeafHelp(leaf string) string {
	switch leaf {
	case "show":
		return helpSkillShow
	case "install":
		return helpSkillInstall
	case "remove":
		return helpSkillRemove
	default:
		return ""
	}
}

// runSkill implements the skill subcommand index and dispatches its leaves.
// Parent flags stop at the subcommand; leaves accept only --help.
func runSkill(args []string, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("skill", pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	fs.SetInterspersed(false)
	help := fs.Bool("help", false, "show help")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}
	positional := fs.Args()
	if *help && len(positional) > 0 {
		return fail(stderr, codeInvalidFlag, fmt.Sprintf("unexpected argument %q: --help takes no arguments", positional[0]))
	}
	if *help || len(positional) == 0 {
		fmt.Fprint(stdout, skillMenu(colorEnabled(stdout)))
		return exitOK
	}
	leaf := positional[0]
	switch leaf {
	case "show", "install", "remove":
		return runSkillLeaf(leaf, positional[1:], stdout, stderr)
	default:
		return fail(stderr, codeUnknownCommand, fmt.Sprintf("unknown command %q: run 'blip skill --help'", leaf))
	}
}

func runSkillLeaf(leaf string, args []string, stdout, stderr io.Writer) int {
	fs := pflag.NewFlagSet("skill "+leaf, pflag.ContinueOnError)
	fs.SetOutput(io.Discard)
	help := fs.Bool("help", false, "show help")
	if err := fs.Parse(args); err != nil {
		return fail(stderr, codeInvalidFlag, err.Error())
	}
	if extra := fs.Args(); len(extra) > 0 {
		return fail(stderr, codeInvalidFlag, fmt.Sprintf("unexpected argument %q", extra[0]))
	}
	if *help {
		fmt.Fprint(stdout, skillLeafHelp(leaf))
		return exitOK
	}
	switch leaf {
	case "show":
		fmt.Fprint(stdout, skillGuide)
		return exitOK
	case "install":
		return runSkillChange("install", stdout, stderr)
	case "remove":
		return runSkillChange("remove", stdout, stderr)
	default:
		return fail(stderr, codeUnknownCommand, fmt.Sprintf("unknown command %q: run 'blip skill --help'", leaf))
	}
}

// runSkillChange performs install or remove for both destinations in order.
// Each destination is attempted and its outcome preserved even if another
// path fails; no rollback happens.
func runSkillChange(op string, stdout, stderr io.Writer) int {
	shared, claude, err := resolveSkillPaths()
	if err != nil {
		return fail(stderr, codeSkillIO, fmt.Sprintf("skill %s failed: %v", op, err))
	}

	results := make([]skillPathResult, 0, 2)
	results = append(results, handleSkillPath(op, shared))
	if op == "install" && !claudeOnPath() {
		results = append(results, skillPathResult{outcome: skillOutcome{
			Path:   claude,
			Status: "skipped",
			Reason: reasonClaudeNotFound,
		}})
	} else {
		results = append(results, handleSkillPath(op, claude))
	}

	hasConflict, hasIO := false, false
	outcomes := make([]skillOutcome, 0, len(results))
	for _, result := range results {
		outcomes = append(outcomes, result.outcome)
		if result.failure == nil {
			continue
		}
		if result.failure.code == codeSkillIO {
			hasIO = true
		} else {
			hasConflict = true
		}
	}
	if hasConflict || hasIO {
		code := codeSkillConflict
		if hasIO {
			code = codeSkillIO
		}
		return fail(stderr, code, fmt.Sprintf("skill %s failed: %s", op, formatSkillResults(results)))
	}

	payload, err := json.Marshal(skillPayload{Paths: outcomes})
	if err != nil {
		return fail(stderr, codeSkillIO, fmt.Sprintf("skill %s failed: could not render result", op))
	}
	fmt.Fprintf(stdout, "%s\n", payload)
	return exitOK
}

func resolveSkillPaths() (shared, claude string, err error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", "", fmt.Errorf("cannot determine home directory: %v", err)
	}
	if !filepath.IsAbs(home) {
		return "", "", fmt.Errorf("home directory %q is not absolute", home)
	}
	shared = filepath.Join(home, ".agents", "skills", "blip", "SKILL.md")
	claude = filepath.Join(home, ".claude", "skills", "blip", "SKILL.md")
	return shared, claude, nil
}

// claudeOnPath reports whether LookPath finds claude without running it.
// ErrDot still means an executable was found, just via a relative PATH entry.
func claudeOnPath() bool {
	_, err := exec.LookPath("claude")
	if err == nil {
		return true
	}
	return errors.Is(err, exec.ErrDot)
}

// handleSkillPath is the single per-destination handler shared by both paths
// and both operations. It checks the blip directory before the wrapper and
// never touches an existing symlink, nonregular path, or differing wrapper.
func handleSkillPath(op, wrapper string) skillPathResult {
	dir := filepath.Dir(wrapper)
	info, err := os.Lstat(dir)
	if err != nil {
		if os.IsNotExist(err) {
			if op == "remove" {
				return completedSkillPath(wrapper, "absent")
			}
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return failedSkillPath(wrapper, codeSkillIO, fmt.Sprintf("cannot create skill directory: %v", err))
			}
		} else {
			return failedSkillPath(wrapper, codeSkillIO, fmt.Sprintf("cannot inspect skill directory: %v", err))
		}
	} else {
		if info.Mode()&os.ModeSymlink != 0 {
			return failedSkillPath(wrapper, codeSkillConflict, "skill directory is a symlink")
		}
		if !info.IsDir() {
			if info.Mode().IsRegular() {
				return failedSkillPath(wrapper, codeSkillIO, "skill directory path is a regular file, not a directory")
			}
			return failedSkillPath(wrapper, codeSkillIO, "skill directory path is not a directory")
		}
	}

	wrapperInfo, err := os.Lstat(wrapper)
	if err != nil {
		if os.IsNotExist(err) {
			if op == "remove" {
				return completedSkillPath(wrapper, "absent")
			}
			if err := createSkillWrapperExclusive(wrapper); err != nil {
				return failedSkillPath(wrapper, codeSkillIO, fmt.Sprintf("cannot create skill wrapper: %v", err))
			}
			return completedSkillPath(wrapper, "installed")
		}
		return failedSkillPath(wrapper, codeSkillIO, fmt.Sprintf("cannot inspect skill wrapper: %v", err))
	}

	if !wrapperInfo.Mode().IsRegular() {
		switch {
		case wrapperInfo.Mode()&os.ModeSymlink != 0:
			return failedSkillPath(wrapper, codeSkillConflict, "skill wrapper is a symlink")
		case wrapperInfo.IsDir():
			return failedSkillPath(wrapper, codeSkillConflict, "skill wrapper is a directory, not a regular file")
		default:
			return failedSkillPath(wrapper, codeSkillConflict, "skill wrapper is not a regular file")
		}
	}

	matches, err := wrapperMatches(wrapper, wrapperInfo.Size())
	if err != nil {
		return failedSkillPath(wrapper, codeSkillIO, fmt.Sprintf("cannot read skill wrapper: %v", err))
	}
	if !matches {
		return failedSkillPath(wrapper, codeSkillConflict, "existing skill wrapper differs from the bundled wrapper")
	}
	if op == "install" {
		return completedSkillPath(wrapper, "unchanged")
	}
	if err := os.Remove(wrapper); err != nil {
		return failedSkillPath(wrapper, codeSkillIO, fmt.Sprintf("cannot remove skill wrapper: %v", err))
	}
	return completedSkillPath(wrapper, "removed")
}

func createSkillWrapperExclusive(path string) error {
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	n, writeErr := io.WriteString(f, skillWrapper)
	closeErr := f.Close()
	if writeErr != nil {
		return writeErr
	}
	if n != len(skillWrapper) {
		return io.ErrShortWrite
	}
	return closeErr
}

// wrapperMatches compares a regular wrapper to the bundled bytes with a
// size check first and a read bounded by the wrapper length plus one byte.
func wrapperMatches(path string, size int64) (bool, error) {
	if size != int64(len(skillWrapper)) {
		return false, nil
	}
	f, err := os.Open(path)
	if err != nil {
		return false, err
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, int64(len(skillWrapper))+1))
	if err != nil {
		return false, err
	}
	return string(data) == skillWrapper, nil
}

func formatSkillResults(results []skillPathResult) string {
	parts := make([]string, 0, len(results))
	for _, result := range results {
		switch {
		case result.failure != nil:
			parts = append(parts, fmt.Sprintf("%s: %s: %s", result.failure.code, result.outcome.Path, result.failure.detail))
		case result.outcome.Reason != "":
			parts = append(parts, fmt.Sprintf("%s: %s (%s)", result.outcome.Status, result.outcome.Path, result.outcome.Reason))
		default:
			parts = append(parts, fmt.Sprintf("%s: %s", result.outcome.Status, result.outcome.Path))
		}
	}
	return strings.Join(parts, "; ")
}
