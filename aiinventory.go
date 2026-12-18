package main

import (
	"errors"
	"flag"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/jtizdev/ai-inventory/internal/aiinv"
)

// errNewSubprocessor is returned by --fail-on-added when the diff adds a provider.
var errNewSubprocessor = errors.New("new AI subprocessor added since the previous inventory")

// runAIInventory scans a repository for AI/LLM providers and writes
// ai-subprocessors.json, AI-SUBPROCESSORS.md and ai-questionnaire-draft.md.
// Local only: it reads files and writes the reports, nothing else.
func runAIInventory(args []string, stdout io.Writer) error {
	fs := flag.NewFlagSet("ai-inventory", flag.ContinueOnError)
	out := fs.String("out", "ai-inventory", "directory to write the reports into")
	repo := fs.String("repo", "", "repository name shown in the reports (default: the scanned directory name)")
	commit := fs.String("commit", "", "commit sha recorded in the reports")
	diff := fs.String("diff", "", "previous ai-subprocessors.json: also write ai-subprocessors-changes.md listing added/removed providers")
	failOnAdded := fs.Bool("fail-on-added", false, "with --diff, exit 3 when a provider was added, as a subprocessor, unlisted endpoint or customer-key provider (CI change-notice gate)")
	var ignore globList
	fs.Var(&ignore, "ignore", "skip paths whose repo-relative path matches this shell glob (path.Match; a matching directory skips its subtree); repeatable and comma-separated")
	// Accept flags after the path too (`ai-inventory . --out x`).
	var pos []string
	for rest := args; ; {
		if err := fs.Parse(rest); err != nil {
			return err
		}
		if fs.NArg() == 0 {
			break
		}
		pos = append(pos, fs.Arg(0))
		rest = fs.Args()[1:]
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
	if st, err := os.Stat(abs); err != nil || !st.IsDir() {
		return fmt.Errorf("%s: not a directory", root)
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
	inv, err := aiinv.Scan(abs, ignore)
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
	subs, check, byok := 0, 0, 0
	for _, p := range inv.Providers {
		switch {
		case p.Tier == aiinv.TierCustomerKey:
			byok++
		case !p.Subprocessor && p.Tier != aiinv.TierCalled && p.Kind != "framework" && p.Kind != "self-hosted":
			check++
		}
		if p.Subprocessor {
			subs++
			models := strings.Join(p.Models, ", ")
			if models == "" {
				models = "-"
			}
			fmt.Fprintf(stdout, "%-32s %4d refs  %s\n", p.Name, p.Evidence, models)
		}
	}
	fmt.Fprintf(stdout, "%d AI subprocessors, %d more to confirm, %d customer-key providers (see AI-SUBPROCESSORS.md), %d files scanned -> %s\n", subs, check, byok, inv.FilesScanned, *out)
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
