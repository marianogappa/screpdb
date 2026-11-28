// Package crashreport turns an otherwise-silent panic into something a
// non-technical tester can act on: it writes a crash report file next to the
// binary, prints a pre-filled GitHub "new issue" link, and (for GUI builds with
// no visible console) opens that link in the browser. See issue #165.
package crashreport

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"runtime"
	"runtime/debug"
	"sort"
	"strings"
	"sync"
	"sync/atomic"
	"time"

	"github.com/marianogappa/screpdb/internal/appdata"
	"github.com/marianogappa/screpdb/internal/buildinfo"
	"github.com/marianogappa/screpdb/internal/iofacade"
	"github.com/pkg/browser"
)

const (
	crashSubdir   = "crash"
	crashPrefix   = "screpdb-crash-"
	crashSuffix   = ".log"
	maxCrashFiles = 10
)

// openBrowserDefault records whether crash reports should open the prefilled
// GitHub issue in a browser. GUI builds (no visible console) set this true at
// startup via SetOpenBrowser; CLI builds leave it false. Goroutine guards read
// it so they can report consistently without each knowing the build flavor.
var openBrowserDefault atomic.Bool

// SetOpenBrowser sets the process-wide browser preference for crash reports. An
// entrypoint should call it once at startup, before spawning goroutines.
func SetOpenBrowser(open bool) { openBrowserDefault.Store(open) }

// issueOpener overrides how the prefilled issue URL is opened. It holds a
// func(string) error. The zero value falls back to browser.OpenURL, which is
// correct for a Medium-integrity process; the Low-integrity Windows worker
// cannot open a browser itself (issue #237), so its entrypoint sets an opener
// that routes through the Medium launcher's broker.
var issueOpener atomic.Value

// SetOpener overrides how crash reports open the prefilled issue URL. An
// entrypoint should call it once at startup, before spawning goroutines.
func SetOpener(open func(string) error) { issueOpener.Store(open) }

func openIssue(issueURL string) error {
	if v := issueOpener.Load(); v != nil {
		return v.(func(string) error)(issueURL)
	}
	return browser.OpenURL(issueURL)
}

// Guard is deferred at the top of every long-lived goroutine:
//
//	go func() {
//		defer crashreport.Guard()
//		...
//	}()
//
// A panic in a goroutine cannot be caught by a deferred Recover in main — Go
// unwinds only the panicking goroutine's stack — so an unguarded goroutine
// panic kills the whole process with a bare stack trace the GUI user never sees
// (issue #234). Guard writes a crash report, surfaces the prefilled issue link
// (opening the browser per SetOpenBrowser), and exits the process.
func Guard() {
	recovered := recover()
	if recovered == nil {
		return
	}
	Handle(recovered, debug.Stack(), openBrowserDefault.Load())
	os.Exit(2)
}

// GuardNonFatal is deferred at the top of a goroutine that must NOT take down
// the process on panic — e.g. a single ingest run, whose death should leave the
// dashboard serving. On a panic it reports the crash (via Report) and runs the
// optional cleanup so the caller can mark its work failed, then lets the
// goroutine unwind normally. Unlike Guard it never exits. Deferred as:
//
//	defer crashreport.GuardNonFatal(func() { d.finishIngest(err) })
func GuardNonFatal(cleanup func()) {
	recovered := recover()
	if recovered == nil {
		return
	}
	ReportPanic(recovered, debug.Stack())
	if cleanup != nil {
		cleanup()
	}
}

// ReportPanic writes a crash report for an already-recovered panic and surfaces
// the prefilled issue link (opening the browser per SetOpenBrowser) WITHOUT
// exiting. Use it for inline recovery where the surrounding loop should skip
// the failed item and keep going (the caller captures the stack in its own
// recover). Repeats of a panic already reported this run are dropped.
func ReportPanic(recovered any, stack []byte) {
	if recovered == nil || !firstOfItsKind(recovered, stack) {
		return
	}
	Handle(recovered, stack, openBrowserDefault.Load())
}

// GuardQuietly is deferred around one unit of work that must survive a panic
// and recurs on its own — a committer mutation, a loader worker, a progress
// tick, an event fan-out. It reports the panic (once per site, without opening
// a browser tab) and lets the caller carry on with the next unit:
//
//	defer crashreport.GuardQuietly()
//
// Use GuardNonFatal instead for a one-shot goroutine, where opening the issue
// link is the only way the user learns the work died.
func GuardQuietly() {
	recovered := recover()
	if recovered == nil {
		return
	}
	ReportPanicQuietly(recovered, debug.Stack())
}

// ReportPanicQuietly is ReportPanic for surfaces that recover in a loop the
// user drives — an HTTP handler the page polls, the library committer — where
// opening a browser tab per occurrence would be worse than the bug. It still
// writes the report file and logs the prefilled issue link.
func ReportPanicQuietly(recovered any, stack []byte) {
	if recovered == nil || !firstOfItsKind(recovered, stack) {
		return
	}
	Handle(recovered, stack, false)
}

// maxDistinctReports caps how many crash reports one run may write: past it,
// retention would start evicting the earliest report, which is usually the
// root cause.
const maxDistinctReports = 20

var (
	seenMu    sync.Mutex
	seenSites = map[string]struct{}{}
	// Report filenames are second-granular, and a recovered loop can panic
	// several times in one second; without this they would overwrite each other.
	reportSeq atomic.Uint64
)

// firstOfItsKind reports whether this panic site has not been reported yet.
// Recovered goroutines and handlers keep running, so the same bug can recur
// every tick or every poll; without this a single bug would write a crash file
// per occurrence and bury the report that matters.
func firstOfItsKind(recovered any, stack []byte) bool {
	key := panicSite(recovered, stack)
	seenMu.Lock()
	defer seenMu.Unlock()
	if _, ok := seenSites[key]; ok {
		return false
	}
	if len(seenSites) >= maxDistinctReports {
		return false
	}
	seenSites[key] = struct{}{}
	return true
}

// panicSite identifies a panic by its cause and the first few frames of its
// stack, so the same bug hit twice collapses to one report while a different
// bug with the same message still gets its own.
func panicSite(recovered any, stack []byte) string {
	const frameLines = 8
	lines := strings.SplitN(string(stack), "\n", frameLines+1)
	if len(lines) > frameLines {
		lines = lines[:frameLines]
	}
	return firstLine(fmt.Sprint(recovered)) + "\x00" + strings.Join(lines, "\n")
}

// resetReportedSites clears the reported-panic set. Tests only.
func resetReportedSites() {
	seenMu.Lock()
	defer seenMu.Unlock()
	seenSites = map[string]struct{}{}
}

// newIssueURL is the GitHub endpoint that opens a blank issue editor. We
// pre-fill the title/body via query params rather than pointing at a specific
// issue-form template so the link keeps working regardless of template changes
// (blank issues must stay enabled in .github/ISSUE_TEMPLATE/config.yml).
const newIssueURL = "https://github.com/marianogappa/screpdb/issues/new"

// maxStackChars caps the stack trace embedded in the issue URL. The full,
// untruncated trace always lands in the crash report file; this only keeps the
// pre-filled URL comfortably under GitHub's length limit.
const maxStackChars = 4000

// Report captures everything known about a crash at the moment it happened.
type Report struct {
	When    time.Time
	Version string
	Commit  string
	GOOS    string
	GOARCH  string
	Cause   string // the recovered panic value, formatted
	Stack   string // full goroutine stack from debug.Stack()
}

// Recover is meant to be deferred at the top of main() or a long-lived
// goroutine:
//
//	defer crashreport.Recover(false)
//
// On a non-nil panic it writes a crash report, surfaces a pre-filled issue link
// (opening the browser when openBrowser is true, for GUI builds), and exits the
// process. On a clean return it does nothing.
func Recover(openBrowser bool) {
	recovered := recover()
	if recovered == nil {
		return
	}
	Handle(recovered, debug.Stack(), openBrowser)
	os.Exit(2)
}

// Handle processes an already-recovered panic. It is exported (separately from
// Recover) so callers that capture the stack themselves, and tests, can drive
// it directly. It never re-panics.
func Handle(recovered any, stack []byte, openBrowser bool) {
	r := Capture(recovered, stack)
	path, writeErr := r.write()
	issueURL := r.IssueURL()

	const rule = "──────────────────────────────────────────────────────────────"
	fmt.Fprintln(os.Stderr, "\n"+rule)
	fmt.Fprintln(os.Stderr, "screpdb crashed — sorry about that!")
	fmt.Fprintf(os.Stderr, "Build: %s (%s) on %s/%s\n", r.Version, r.Commit, r.GOOS, r.GOARCH)
	if writeErr == nil {
		fmt.Fprintf(os.Stderr, "A crash report was saved to:\n  %s\n", path)
	}
	fmt.Fprintln(os.Stderr, "\nPlease help fix this by opening a pre-filled issue:")
	fmt.Fprintf(os.Stderr, "  %s\n", issueURL)
	fmt.Fprintln(os.Stderr, rule)

	if openBrowser {
		_ = openIssue(issueURL)
	}
}

// Capture builds a Report from a recovered panic value and a stack trace.
func Capture(recovered any, stack []byte) Report {
	return Report{
		When:    time.Now().UTC(),
		Version: buildinfo.Version,
		Commit:  buildinfo.Commit,
		GOOS:    runtime.GOOS,
		GOARCH:  runtime.GOARCH,
		Cause:   fmt.Sprint(recovered),
		Stack:   string(stack),
	}
}

// FileText is the full, untruncated crash report written to disk.
func (r Report) FileText() string {
	return fmt.Sprintf(`screpdb crash report
====================
time:    %s
version: %s
commit:  %s
os/arch: %s/%s

panic: %s

%s
`, r.When.Format(time.RFC3339), r.Version, r.Commit, r.GOOS, r.GOARCH, r.Cause, r.Stack)
}

// IssueURL builds a GitHub "new issue" link with the title and body pre-filled
// from the crash details, so a tester only has to click and submit.
func (r Report) IssueURL() string {
	q := url.Values{}
	q.Set("title", "crash: "+firstLine(r.Cause))
	q.Set("labels", "bug,crash")
	q.Set("body", r.issueBody())
	return newIssueURL + "?" + q.Encode()
}

func (r Report) issueBody() string {
	stack := r.Stack
	if len(stack) > maxStackChars {
		stack = stack[:maxStackChars] + "\n…(truncated — full stack is in the crash report file)…"
	}
	var b strings.Builder
	b.WriteString("**What happened?**\n")
	b.WriteString("screpdb crashed. Please describe what you were doing when it happened, and attach the replay if one was involved.\n\n")
	fmt.Fprintf(&b, "**Version:** %s (%s)\n", r.Version, r.Commit)
	fmt.Fprintf(&b, "**OS / Arch:** %s/%s\n\n", r.GOOS, r.GOARCH)
	b.WriteString("**Panic**\n```\n")
	b.WriteString(r.Cause)
	b.WriteString("\n```\n\n**Stack trace**\n```\n")
	b.WriteString(stack)
	b.WriteString("\n```\n")
	return b.String()
}

// write saves the full report under <app-data>/crash/ (issue #410) and returns
// its absolute path. After writing it prunes old reports beyond maxCrashFiles.
// If the app-data root cannot be resolved it falls back to a working-directory-
// relative name so the panic handler never fails hard.
func (r Report) write() (string, error) {
	name := fmt.Sprintf("%s%s-%06d%s", crashPrefix, r.When.Format("20060102-150405"), reportSeq.Add(1), crashSuffix)
	target := name
	var crashDir string
	if dir, err := appdata.Dir(); err == nil {
		crashDir = filepath.Join(dir, crashSubdir)
		_ = iofacade.MkdirAll(crashDir, 0o755)
		target = filepath.Join(crashDir, name)
	}
	if err := iofacade.WriteFile(target, []byte(r.FileText()), 0o644); err != nil {
		return "", err
	}
	if crashDir != "" {
		pruneOldReports(crashDir)
	}
	abs, err := filepath.Abs(target)
	if err != nil {
		return target, nil
	}
	return abs, nil
}

// pruneOldReports keeps only the newest maxCrashFiles crash reports in dir.
func pruneOldReports(dir string) {
	entries, err := iofacade.ReadDir(dir)
	if err != nil {
		return
	}
	var logs []string
	for _, e := range entries {
		n := e.Name()
		if strings.HasPrefix(n, crashPrefix) && strings.HasSuffix(n, crashSuffix) && !e.IsDir() {
			logs = append(logs, n)
		}
	}
	if len(logs) <= maxCrashFiles {
		return
	}
	sort.Strings(logs)
	for _, n := range logs[:len(logs)-maxCrashFiles] {
		_ = iofacade.Remove(filepath.Join(dir, n))
	}
}

func firstLine(s string) string {
	s = strings.TrimSpace(s)
	if i := strings.IndexByte(s, '\n'); i >= 0 {
		s = s[:i]
	}
	if len(s) > 120 {
		s = s[:120]
	}
	if s == "" {
		return "unexpected panic"
	}
	return s
}
