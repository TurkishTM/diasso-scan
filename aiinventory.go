package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime/debug"
	"strings"
	"sync/atomic"
	"time"

	"github.com/diasso-dev/ai-inventory/internal/aiinv"
)

// errNewSubprocessor is returned by --fail-on-added when the diff adds a provider.
var errNewSubprocessor = errors.New("new AI subprocessor added since the previous inventory")

// runAIInventory scans a repository for AI/LLM providers and writes
// ai-subprocessors.json, AI-SUBPROCESSORS.md and ai-questionnaire-draft.md.
// Local only: it reads files and writes the reports, nothing else.
func runAIInventory(args []string, stdout io.Writer) error {
	fset := flag.NewFlagSet("ai-inventory", flag.ContinueOnError)
	version := fset.Bool("version", false, "print the version and exit")
	out := fset.String("out", "ai-inventory", "directory to write the reports into")
	repo := fset.String("repo", "", "repository name shown in the reports (default: the scanned directory name)")
	commit := fset.String("commit", "", "commit sha recorded in the reports")
	diff := fset.String("diff", "", "previous ai-subprocessors.json: also write ai-subprocessors-changes.md listing added/removed providers")
	failOnAdded := fset.Bool("fail-on-added", false, "with --diff, exit 3 when a provider was added, as a subprocessor, unlisted endpoint or customer-key provider (CI change-notice gate)")
	var ignore globList
	fset.Var(&ignore, "ignore", "skip paths whose repo-relative path matches this shell glob (path.Match; a matching directory skips its subtree); repeatable and comma-separated")
	// Accept flags after the path too (`ai-inventory . --out x`).
	var pos []string
	for rest := args; ; {
		if err := fset.Parse(rest); err != nil {
			return err
		}
		if fset.NArg() == 0 {
			break
		}
		pos = append(pos, fset.Arg(0))
		rest = fset.Args()[1:]
	}
	if *version {
		v := "(devel)"
		if bi, ok := debug.ReadBuildInfo(); ok && bi.Main.Version != "" {
			v = bi.Main.Version
		}
		fmt.Fprintf(stdout, "ai-inventory %s\n", v)
		return nil
	}
	if len(pos) > 1 {
		return fmt.Errorf("one path at most, got %d", len(pos))
	}
	root := "."
	if len(pos) == 1 {
		root = pos[0]
	}
	abs, err := filepath.Abs(root)
	if err != nil {
		return err
	}
	if st, err := os.Stat(abs); errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("%s: no such path", root)
	} else if err != nil {
		return err
	} else if !st.IsDir() {
		return fmt.Errorf("%s: not a directory", root)
	}
	// Report paths are always slash paths, and path.Match reads `\` as an
	// escape, so a Windows-style `app\api\*` would silently match nothing.
	for i, g := range ignore {
		ignore[i] = strings.ReplaceAll(g, `\`, "/")
		if _, err := path.Match(ignore[i], ""); err != nil {
			return fmt.Errorf("--ignore %q: %v", g, err)
		}
	}
	var prev *aiinv.Inventory
	if *diff != "" { // read before writing: --diff may point into --out
		if prev, err = aiinv.ReadJSON(*diff); err != nil {
			return err
		}
	}
	// Never inventory the report directory itself.
	if outAbs, err := filepath.Abs(*out); err == nil {
		if rel, err := filepath.Rel(abs, outAbs); err == nil && rel != "." && !strings.HasPrefix(rel, "..") {
			ignore = append(ignore, filepath.ToSlash(rel))
		}
	}
	var seen atomic.Int64
	stop := func() {}
	if st, err := os.Stderr.Stat(); err == nil && st.Mode()&os.ModeCharDevice != 0 {
		// ponytail: char device = terminal (or /dev/null, where the lines are harmless).
		stop = progress(os.Stderr, 5*time.Second, &seen)
	}
	inv, err := aiinv.ScanProgress(abs, ignore, &seen)
	stop()
	if err != nil {
		return err
	}
	inv.Repo, inv.Commit = *repo, *commit
	if inv.Repo == "" {
		inv.Repo = filepath.Base(abs)
	}
	if err := aiinv.WriteAll(abs, *out, inv); err != nil {
		return err
	}
	subs, check, byok, width := 0, 0, 0, 32
	for _, p := range inv.Providers {
		if p.Subprocessor {
			width = max(width, len(p.Name))
		}
	}
	for _, p := range inv.Providers {
		switch {
		case p.Tier == aiinv.TierCustomerKey:
			byok++
		case !p.Subprocessor && p.Tier != aiinv.TierCalled && p.Kind != "framework" && p.Kind != "self-hosted" && !aiinv.IsLocal(p.ID):
			check++
		}
		if p.Subprocessor {
			subs++
			models := strings.Join(p.Models, ", ")
			if models == "" {
				models = "-"
			}
			fmt.Fprintf(stdout, "%-*s %4d refs  %s\n", width, p.Name, p.Evidence, models)
		}
	}
	skipped := ""
	if inv.SkippedByType > 0 {
		skipped = fmt.Sprintf(" (%d skipped by type)", inv.SkippedByType)
	}
	fmt.Fprintf(stdout, "%s, %d more to confirm, %s (see AI-SUBPROCESSORS.md), %s scanned%s -> %s\n",
		plural(subs, "AI subprocessor"), check, plural(byok, "customer-key provider"), plural(inv.FilesScanned, "file"), skipped, *out)
	if prev == nil {
		return nil
	}
	ch := aiinv.Diff(prev, inv)
	f, err := aiinv.CreateFile(*out, "ai-subprocessors-changes.md")
	if err != nil {
		return err
	}
	err = aiinv.WriteChanges(f, prev, inv, ch)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	added := false
	for _, c := range ch {
		fmt.Fprintf(stdout, "%s: %s %s\n", c.OpText(), c.Provider.Name, strings.Join(c.Models, " "))
		added = added || strings.HasPrefix(c.Op, "added")
	}
	if len(ch) == 0 {
		fmt.Fprintln(stdout, "no AI subprocessor changes")
	}
	if added && *failOnAdded {
		return errNewSubprocessor
	}
	return nil
}

// plural returns "1 file", "2 files".
func plural(n int, noun string) string {
	if n == 1 {
		return "1 " + noun
	}
	return fmt.Sprintf("%d %ss", n, noun)
}

// progress prints a line to w every interval until the returned stop is
// called, so a long scan on a big repo does not look hung.
func progress(w io.Writer, every time.Duration, files *atomic.Int64) (stop func()) {
	start := time.Now()
	done := make(chan struct{})
	finished := make(chan struct{})
	go func() {
		defer close(finished)
		t := time.NewTicker(every)
		defer t.Stop()
		for {
			select {
			case <-done:
				return
			case <-t.C:
				fmt.Fprintf(w, "ai-inventory: still scanning, %d files read in %s\n", files.Load(), time.Since(start).Round(time.Second))
			}
		}
	}()
	return func() { close(done); <-finished }
}
