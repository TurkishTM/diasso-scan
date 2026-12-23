package scanner

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"unicode"
)

// WriteJSON writes the machine-readable inventory.
func WriteJSON(w io.Writer, inv *Inventory) error {
	enc := json.NewEncoder(w)
	enc.SetIndent("", "  ")
	enc.SetEscapeHTML(false)
	return enc.Encode(inv)
}

// ReadJSON loads a previous inventory (for diff mode).
func ReadJSON(p string) (*Inventory, error) {
	b, err := os.ReadFile(p)
	if err != nil {
		return nil, err
	}
	var inv Inventory
	if err := json.Unmarshal(b, &inv); err != nil {
		return nil, fmt.Errorf("%s: %w", p, err)
	}
	if inv.Schema != Schema {
		return nil, fmt.Errorf("%s: schema %q, want %q", p, inv.Schema, Schema)
	}
	return &inv, nil
}

// ErrSymlink is returned when an output path is a symlink: a committed link
// could otherwise redirect the report write outside the workspace.
var ErrSymlink = errors.New("refusing to write through a symlink")

// SafeDir creates dir, refusing it (and every component below root, when dir
// is inside root) if any of them is a symlink or a Windows junction. root may
// be "".
func SafeDir(root, dir string) error {
	abs, err := filepath.Abs(dir)
	if err != nil {
		return err
	}
	l := ""
	if isLink(abs) {
		l = abs
	} else if r, err := filepath.Abs(root); root != "" && err == nil {
		l = linkBelow(r, abs)
	}
	if l != "" {
		return fmt.Errorf("%s: %w", l, ErrSymlink)
	}
	return os.MkdirAll(abs, 0o755)
}

// isLink: p is a symlink, or a junction (mount point) on Windows, which Go
// 1.23+ reports as irregular, not as a symlink. Other irregular directories
// (OneDrive folders carry a cloud reparse tag) keep ModeDir and are fine.
func isLink(p string) bool {
	fi, err := os.Lstat(p)
	return err == nil && (fi.Mode()&os.ModeSymlink != 0 || fi.Mode()&os.ModeIrregular != 0 && !fi.IsDir())
}

// linkBelow returns the first component of p below dir that is a link (see
// isLink), or "" if there is none or p is not inside dir. dir itself is not
// checked.
func linkBelow(dir, p string) string {
	rel, err := filepath.Rel(dir, p)
	if err != nil || rel == "." || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return ""
	}
	for _, c := range strings.Split(rel, string(filepath.Separator)) {
		dir = filepath.Join(dir, c)
		if isLink(dir) {
			return dir
		}
	}
	return ""
}

// samePath: a and b name the same path (case-insensitive on Windows, where
// filepath.Rel is).
func samePath(a, b string) bool {
	rel, err := filepath.Rel(a, b)
	return err == nil && rel == "."
}

// WriteFile writes dir/name through a temp file in dir and a rename, so an
// interrupt or a full disk never leaves a half-written report (QA-1219 L3). A
// symlink or any non-regular file at that path is refused.
func WriteFile(dir, name string, fn func(io.Writer) error) error {
	p := filepath.Join(dir, name)
	if fi, err := os.Lstat(p); err == nil && !fi.Mode().IsRegular() {
		if fi.Mode()&os.ModeSymlink != 0 {
			return fmt.Errorf("%s: %w", p, ErrSymlink)
		}
		return fmt.Errorf("%s: not a regular file", p)
	}
	f, err := os.CreateTemp(dir, "."+name+".tmp*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name()) // no-op after the rename
	err = fn(f)
	if cerr := f.Close(); err == nil {
		err = cerr
	}
	if err == nil {
		err = os.Chmod(f.Name(), 0o644)
	}
	if err != nil {
		return err
	}
	return os.Rename(f.Name(), p) // rename replaces a symlink itself, never its target
}

// WriteAll writes the three outputs into dir (see SafeDir for root).
func WriteAll(root, dir string, inv *Inventory) error {
	if err := SafeDir(root, dir); err != nil {
		return err
	}
	for _, o := range []struct {
		name string
		fn   func(io.Writer, *Inventory) error
	}{{"ai-subprocessors.json", WriteJSON}, {"AI-SUBPROCESSORS.md", WritePage}, {"ai-questionnaire-draft.md", WriteQuestionnaire}} {
		if err := WriteFile(dir, o.name, func(w io.Writer) error { return o.fn(w, inv) }); err != nil {
			return err
		}
	}
	return nil
}

var flagText = map[string]string{
	"store:false":             "store=false requested",
	"responses-store-default": "Responses API call without store=false: OpenAI stores responses by default (30 days) unless the account has zero data retention",
	"store:true":              "store=true (vendor keeps responses)",
	"zdr-requested":           "zero data retention requested",
	"fine-tune-upload":        "fine-tuning job (data sent for training a custom model)",
	"batch-upload":            "batch job (inputs held by vendor until processed)",
	"file-upload":             "file upload to vendor",
	"provider-side-storage":   "vendor-side storage (assistants / vector stores)",
	"end-user-id":             "end-user id sent",
	"streaming":               "streaming",
	"tool-calling":            "tool / function calling",
	"plaintext-http":          "non-TLS (http://) endpoint",
	"file-upload:fine-tune":   "file uploaded for fine-tuning",
	"file-upload:batch":       "file uploaded for batch processing",
	"file-upload:assistants":  "file uploaded for assistants (stored by vendor)",
	"file-upload:user_data":   "file uploaded (user_data, stored by vendor)",
	"file-upload:vision":      "image file uploaded",
	"file-upload:evals":       "file uploaded for evals",
	"file-or-image-input":     "file / image input",
	"tenant-scoped":           "tenant / namespace filter in call",
	"no-approval":             "tool approval set to never",
	"feedback-to-vendor":      "feedback sent to vendor",
}

// retentionFlags are the flags that answer "is data stored / trained on".
var retentionFlags = []string{"store:false", "store:true", "responses-store-default", "zdr-requested", "fine-tune-upload", "batch-upload", "provider-side-storage",
	"file-upload", "file-upload:fine-tune", "file-upload:batch", "file-upload:assistants", "file-upload:user_data", "file-upload:vision", "file-upload:evals"}

var kindLabel = map[string]string{"llm": "LLM / AI API", "web": "Web search / scraping", "vector-db": "Vector database", "observability": "LLM tracing", "framework": "Library", "self-hosted": "Self-hosted", "sandbox": "Agent sandbox / hosting"}

func ft(f string) string {
	if t, ok := flagText[f]; ok {
		return t
	}
	return f
}

func orNot(s []string) string {
	if len(s) == 0 {
		return "not set in code"
	}
	return strings.Join(s, ", ")
}

func cell(s string) string { return strings.ReplaceAll(s, "|", `\|`) }

// ref: an evidence item's file:line, a link to that line at the scanned
// commit when blobURL knows where the file lives.
func ref(f Finding, base string) string {
	at := f.File
	if f.Line > 0 {
		at = fmt.Sprintf("%s:%d", f.File, f.Line)
	}
	if base == "" {
		return mdCode(at)
	}
	parts := strings.Split(f.File, "/")
	for i, p := range parts {
		parts[i] = url.PathEscape(p) // ( ) < > and spaces too, so a file name cannot end the link
	}
	u := base + strings.Join(parts, "/")
	if f.Line > 0 {
		u += "#L" + strconv.Itoa(f.Line)
	}
	return "[" + mdCode(at) + "](" + u + ")"
}

var (
	ghNameRe = regexp.MustCompile(`^[A-Za-z0-9_.-]+$`)
	shaRe    = regexp.MustCompile(`^[0-9a-f]{7,64}$`)
)

// blobURL: where the scanned files live at the scanned commit, when the report
// names a GitHub repo (--repo github.com/owner/name, as the Action passes) and
// a commit sha. "" for other hosts and local scans: evidence stays plain text.
// ponytail: GitHub only; GitLab and others have their own URL shapes.
func blobURL(inv *Inventory) string {
	r := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(inv.Repo, "https://"), "http://"), ".git")
	rest, ok := strings.CutPrefix(r, "github.com/")
	owner, name, two := strings.Cut(rest, "/")
	if !ok || !two || !ghNameRe.MatchString(owner) || !ghNameRe.MatchString(name) || name == "." || name == ".." || !shaRe.MatchString(inv.Commit) {
		return ""
	}
	return "https://github.com/" + owner + "/" + name + "/blob/" + inv.Commit + "/"
}

// mdPath escapes control and format characters (newlines, bidi overrides
// such as U+202E) with strconv.Quote, so a hostile file name cannot inject
// headings or reorder text. Other characters are kept: the path stays real.
func mdPath(p string) string {
	if strings.IndexFunc(p, func(r rune) bool { return r < 0x20 || r == 0x7f || unicode.Is(unicode.Cf, r) }) >= 0 {
		p = strconv.Quote(p)
	}
	return p
}

// mdCode: a path as a code span, so raw HTML and link syntax in a file name
// render as text. A name with backticks gets a longer fence (CommonMark),
// so it cannot close the span; "|" is kept (no path is put in a table).
func mdCode(p string) string {
	p = mdPath(p)
	longest, run := 0, 0
	for i := 0; i < len(p); i++ {
		if p[i] == '`' {
			run++
			longest = max(longest, run)
		} else {
			run = 0
		}
	}
	if longest == 0 {
		return "`" + p + "`"
	}
	fence := strings.Repeat("`", longest+1)
	return fence + " " + p + " " + fence
}

// tierLabel: the tier as shown in the Markdown reports.
func tierLabel(t string) string {
	return map[string]string{TierCalled: "Called in code", TierMentioned: "Mentioned only", TierUnlisted: "Unlisted endpoint", TierCustomerKey: "Customer key"}[t]
}

func mdPaths(ps []string) string {
	out := make([]string, len(ps))
	for i, p := range ps {
		out[i] = mdCode(p)
	}
	return strings.Join(out, ", ")
}

func evidenceFor(inv *Inventory, keep func(Finding) bool) []Finding {
	var out []Finding
	for _, f := range inv.Findings {
		if keep(f) {
			out = append(out, f)
		}
	}
	return out
}

func hasFlag(f Finding, flags ...string) bool {
	for _, x := range flags {
		if contains(f.Flags, x) || (f.Kind == "flag" && f.Match == x) {
			return true
		}
	}
	return false
}

func describe(f Finding) string {
	f.Match = strings.NewReplacer("`", "'", "\n", " ", "\r", " ").Replace(f.Match)
	switch f.Kind {
	case "import":
		return "imports `" + f.Match + "`"
	case "dependency":
		return "declares dependency `" + f.Match + "`"
	case "env":
		return "reads env var `" + f.Match + "`"
	case "endpoint":
		return "endpoint `" + f.Match + "`"
	case "host":
		if f.site {
			return "vendor site `" + f.Match + "` (login, console or docs, not an AI API call)"
		}
		return "host string `" + f.Match + "` (not a request)"
	case "vendor-call":
		if f.lcKw {
			return "`" + f.Match + "` (LangChain sends to this provider)"
		}
		return "`" + f.Match + "`"
	case "model":
		if f.liteRoute {
			return "model `" + f.Match + "` (LiteLLM sends to this provider)"
		}
		if f.lcRoute {
			return "model `" + f.Match + "` (LangChain sends to this provider)"
		}
		if f.pydRoute {
			return "model `" + f.Match + "` (Pydantic AI sends to this provider)"
		}
		if f.msRoute {
			return "model `" + f.Match + "` (Mastra sends to this provider)"
		}
		return "model `" + f.Match + "`"
	case "region":
		return "region `" + f.Match + "`"
	case "flag":
		return ft(f.Match)
	case "prompt-logging":
		if contains(f.Flags, "trace") {
			return "trace export includes `" + f.Match + "`"
		}
		return "logger call includes `" + f.Match + "`"
	case "prompt-field":
		return "prompt interpolates `" + f.Match + "`"
	case "hardcoded-key":
		return f.Match + " (value not shown)"
	case "lockfile", "codeowners", "dependency-updater":
		return f.Kind
	}
	if appLevel[f.Kind] {
		return f.Kind + ": `" + f.Match + "`"
	}
	s := "`" + f.Match + "`"
	if f.Purpose != "" {
		s += " (" + f.Purpose + ")"
	}
	if f.Model != "" {
		s += ", model `" + f.Model + "`"
	}
	var fl []string
	for _, x := range f.Flags {
		fl = append(fl, ft(x))
	}
	if len(fl) > 0 {
		s += "; " + strings.Join(fl, "; ")
	}
	return s
}

func title(inv *Inventory) string {
	if inv.Repo != "" {
		return inv.Repo
	}
	return "this repository"
}

// skippedText: ", 12 skipped by type" when files were not read because of
// their type (Markdown, images, formats the scanner does not parse).
func skippedText(inv *Inventory) string {
	s := ""
	if inv.SkippedByType > 0 {
		s = fmt.Sprintf(", %d skipped by type", inv.SkippedByType)
	}
	if inv.SkippedBinary > 0 {
		s += fmt.Sprintf(", %d skipped as binary", inv.SkippedBinary)
	}
	if inv.Unreadable > 0 {
		s += fmt.Sprintf(", %d unreadable", inv.Unreadable)
	}
	return s
}

// notRead splits the truncated list: paths the scan could not read or
// skipped as binary (listed in the header, QA-1219 M2/M3) and the rest.
func notRead(inv *Inventory) (paths []string, sizeLimited int) {
	for _, t := range inv.Truncated {
		if p, ok := strings.CutSuffix(t, ": skipped, binary content"); ok {
			paths = append(paths, mdCode(p)+" (binary)")
		} else if p, _, ok := strings.Cut(t, ": unreadable ("); ok {
			paths = append(paths, mdCode(p)+" (unreadable)")
		} else {
			sizeLimited++
		}
	}
	return paths, sizeLimited
}

// SizeSkipped: up to n files the size limits skipped or cut short, in walk
// order (S1: a 1 MB provider catalog skipped without a name hid the app's
// headline vendor).
func SizeSkipped(inv *Inventory, n int) []string {
	var out []string
	for _, t := range inv.Truncated {
		for _, why := range []string{": skipped, larger than", ": skipped, data file larger than", ": skipped, more than", ": cut short ("} {
			if i := strings.LastIndex(t, why); i > 0 && len(out) < n {
				out = append(out, "`"+t[:i]+"`")
				break
			}
		}
	}
	return out
}

func header(w *strings.Builder, inv *Inventory, what string) {
	fmt.Fprintf(w, "# %s: %s\n\n", what, title(inv))
	src := "Generated by `diasso-scan`"
	if inv.ToolVersion != "" {
		src += " " + inv.ToolVersion
	}
	src += " (rules version " + strconv.Itoa(inv.RulesVersion) + ") from source code"
	if inv.Commit != "" {
		src += " at commit `" + inv.Commit + "`"
	}
	fmt.Fprintf(w, "> %s (%d files scanned%s). **Draft: verify before you send or publish.**\n>\n> %s\n", src, inv.FilesScanned, skippedText(inv), inv.Disclaimer)
	paths, sized := notRead(inv)
	if inv.SizeLimited > sized { // truncated lists 100 at most
		sized = inv.SizeLimited
	}
	if sized > 0 {
		fmt.Fprintf(w, ">\n> Size limits: %d file(s) were skipped or cut short, so AI use in them may be missing (%s); see `truncated` in ai-subprocessors.json and check them by hand.\n", sized, strings.Join(SizeSkipped(inv, 3), ", "))
	}
	if n := inv.SkippedBinary + inv.Unreadable; n > 0 {
		more := ""
		if n > len(paths) {
			more = fmt.Sprintf(" and %d more", n-len(paths))
		}
		fmt.Fprintf(w, ">\n> **Not read:** %d file(s) or folder(s) could not be read or look binary, so AI use in them is not in this report: %s%s. Check them by hand.\n", n, strings.Join(paths, ", "), more)
	}
	if len(inv.ExternalAI) > 0 {
		fmt.Fprintf(w, ">\n> **AI code outside this repo:** LLM requests may go through a dependency whose code is not in this repository (%s). The vendors it calls are not in this report: check that package.\n", mdPaths(inv.ExternalAI))
	}
	if n := llmSubprocessors(inv); n >= selectableAt {
		fmt.Fprintf(w, ">\n> **%d LLM vendors are called in code.** An app that lets an admin or user pick the provider lists every provider it supports. This is what the code can send data to, not what one deployment uses: keep the ones your deployment enables.\n", n)
	}
	if s := sampleNote(inv); s != "" {
		fmt.Fprintf(w, ">\n> %s\n", s)
	}
	if u := unanalysedText(inv); u != "" {
		fmt.Fprintf(w, ">\n> **Incomplete:** %s were not analysed (the scanner reads Python and Jupyter notebooks, JavaScript / TypeScript with Svelte, Vue and Astro components, Go, Ruby, Rust, Java, Kotlin, C#, PHP and Swift). AI vendors called from those files are not in this report.\n", u)
	}
	w.WriteString("\n")
}

// sampleNote: when most vendor references sit in sample / dev paths
// (openai-cookbook: OpenAI 1,710 refs, all under examples/), say so, so that
// a short "called in code" list is not read as the repo's whole story.
func sampleNote(inv *Inventory) string {
	dev, total := map[string]int{}, 0
	nDev := 0
	for _, f := range inv.Findings {
		if f.Provider == "" {
			continue
		}
		total++
		if f.Dev {
			nDev++
			dev[f.Provider]++
		}
	}
	if nDev*2 <= total {
		return ""
	}
	var called, samples []string
	var ms []Provider
	for _, p := range inv.Providers {
		switch {
		case p.Subprocessor:
			called = append(called, p.Name)
		case dev[p.ID] > 0:
			ms = append(ms, p)
		}
	}
	sort.SliceStable(ms, func(a, b int) bool { return dev[ms[a].ID] > dev[ms[b].ID] })
	for i, p := range ms {
		if i == 3 {
			samples = append(samples, fmt.Sprintf("%d more", len(ms)-3))
			break
		}
		samples = append(samples, fmt.Sprintf("%s (%s refs)", p.Name, commas(dev[p.ID])))
	}
	s := fmt.Sprintf("**Most references (%s of %s) are in examples, docs, scripts or other sample / dev paths**, which count as Mentioned only. Product code calls: %s.",
		commas(nDev), commas(total), strings.Join(append(called, "none")[:max(len(called), 1)], ", "))
	if len(samples) > 0 {
		s += " Mentioned in samples: " + strings.Join(samples, ", ") + "."
	}
	return s
}

// commas: 1710 -> "1,710".
func commas(n int) string {
	s := strconv.Itoa(n)
	for i := len(s) - 3; i > 0; i -= 3 {
		s = s[:i] + "," + s[i:]
	}
	return s
}

// selectableAt: from this many LLM subprocessors the code is almost surely a
// provider picker (bench bug 10). ponytail: a count, not a per-vendor
// "selectable vs active by default" reading of the provider switch.
const selectableAt = 8

func llmSubprocessors(inv *Inventory) (n int) {
	for _, p := range inv.Providers {
		if p.Subprocessor && p.Kind == "llm" {
			n++
		}
	}
	return n
}

// unanalysedText: "312 Ruby files, 4 Java files", or "".
func unanalysedText(inv *Inventory) string {
	var langs []string
	for l := range inv.Unanalysed {
		langs = append(langs, l)
	}
	sort.Strings(langs)
	for i, l := range langs {
		langs[i] = fmt.Sprintf("%d %s file(s)", inv.Unanalysed[l], l)
	}
	return strings.Join(langs, ", ")
}

// undetermined: most source code is in languages the scanner does not read,
// so "nothing found" is not an answer.
func undetermined(inv *Inventory) bool {
	n := 0
	for _, c := range inv.Unanalysed {
		n += c
	}
	return n > inv.CodeFiles
}

const notDetermined = "Not determined: most source files are in languages the scanner does not analyse (see the note at the top). Answer from your own inventory."

// unconfirmed lists the lower tiers: providers only mentioned in code, and
// client calls to endpoints whose vendor is not known.
func unconfirmed(inv *Inventory) []Provider {
	var out []Provider
	for _, p := range inv.Providers {
		if p.Tier != TierCalled && p.Tier != TierCustomerKey && p.Kind != "framework" && p.Kind != "self-hosted" && !IsLocal(p.ID) {
			out = append(out, p)
		}
	}
	return out
}

func unconfirmedLine(p Provider) string {
	if p.Tier == TierUnlisted {
		return p.Name + " (client call in " + mdPaths(p.Files) + ")"
	}
	return p.Name + " (" + p.Reason + ")"
}

// writeUnconfirmed is the "check these" section shared by both reports.
func writeUnconfirmed(w *strings.Builder, inv *Inventory) {
	uc := unconfirmed(inv)
	if len(uc) == 0 {
		return
	}
	w.WriteString("## Found in code but not called in code: check each before you publish\n\n")
	w.WriteString("These are not in the subprocessor list. An unlisted endpoint receives data, but the code does not show who runs it: name the vendor. A provider that is only mentioned (model ids, env names, host strings, imports without a client call, or eval / example code) may not receive any data: confirm or drop it.\n\n")
	// Unlisted hosts that all come from one file (a provider catalog: fabric's
	// providers_config.go has ~45) share one row, so the list stays readable.
	// ponytail: 3+ hosts in the same single file; the JSON keeps one row each.
	byFile := map[string][]string{}
	for _, p := range uc {
		if p.Tier == TierUnlisted && len(p.Files) == 1 && p.ID != configEndpoint {
			byFile[p.Files[0]] = append(byFile[p.Files[0]], strings.TrimPrefix(p.ID, "endpoint:"))
		}
	}
	for _, p := range uc {
		if hs := byFile[firstOr(p.Files)]; p.Tier == TierUnlisted && len(p.Files) == 1 && p.ID != configEndpoint && len(hs) >= 3 {
			if hs[0] == strings.TrimPrefix(p.ID, "endpoint:") { // once, at the file's first host
				fmt.Fprintf(w, "- %d unlisted AI endpoints in %s (one file, likely a provider catalog; name the vendor of each one the app uses): %s\n",
					len(hs), mdCode(p.Files[0]), mdPaths(hs))
			}
			continue
		}
		fmt.Fprintf(w, "- %s\n", unconfirmedLine(p))
	}
	w.WriteString("\n")
}

func firstOr(s []string) string {
	if len(s) == 0 {
		return ""
	}
	return s[0]
}

// customerKey: providers your customers connect with their own keys.
func customerKey(inv *Inventory) []Provider {
	var out []Provider
	for _, p := range inv.Providers {
		if p.Tier == TierCustomerKey {
			out = append(out, p)
		}
	}
	return out
}

func writeCustomerKey(w *strings.Builder, inv *Inventory) {
	ck := customerKey(inv)
	if len(ck) == 0 {
		return
	}
	w.WriteString("## AI providers your customers connect with their own keys (not your subprocessors)\n\n")
	w.WriteString("The code stores per-customer LLM keys or connections, and builds these clients only with a key passed in at run time. Each customer's own agreement with the provider covers that data. Confirm your hosted service never calls them with your own key; if it does, they are subprocessors.\n\n")
	for _, p := range ck {
		fmt.Fprintf(w, "- %s (%s)\n", p.Name, mdPaths(p.Files[:min(len(p.Files), 5)]))
	}
	w.WriteString("\n")
}

// outboundHosts: one finding per host outside the vendor table that
// AI-related product code calls.
func outboundHosts(inv *Inventory) []Finding {
	var out []Finding
	seen := map[string]bool{}
	for _, f := range inv.Findings {
		if f.Kind == "outbound-host" && !f.Dev && !seen[f.Match] {
			seen[f.Match] = true
			out = append(out, f)
		}
	}
	return out
}

func subprocessors(inv *Inventory) []Provider {
	var out []Provider
	for _, p := range inv.Providers {
		if p.Subprocessor {
			out = append(out, p)
		}
	}
	return out
}

// WritePage writes AI-SUBPROCESSORS.md, a page meant for a trust center.
func WritePage(out io.Writer, inv *Inventory) error {
	var w strings.Builder
	header(&w, inv, "AI subprocessors")
	subs := subprocessors(inv)
	w.WriteString("## AI subprocessors found in code\n\n")
	switch {
	case len(subs) == 0 && inv.Unanalysed != nil:
		fmt.Fprintf(&w, "No AI provider is called in the code the scanner reads. %s were not analysed, so this list is incomplete.\n\n", unanalysedText(inv))
	case len(subs) == 0:
		w.WriteString("No AI provider was found in the scanned code.\n\n")
	default:
		w.WriteString("| Provider | Type | Purpose (from code) | Data sent (best effort, from variable names) | Models | Region | Retention / training flags in code | Evidence |\n|---|---|---|---|---|---|---|---|\n")
		for _, p := range subs {
			var rf []string
			for _, f := range p.Flags {
				if contains(retentionFlags, f) {
					rf = append(rf, ft(f))
				}
			}
			data := p.DataCategories
			if len(data) == 0 {
				data = []string{"not inferable from code"}
			}
			fmt.Fprintf(&w, "| %s | %s | %s | %s | %s | %s | %s | %d refs in %d file(s) |\n",
				cell(p.Name), kindLabel[p.Kind], cell(strings.Join(p.Purposes, "; ")), cell(strings.Join(data, "; ")),
				cell(orNot(p.Models)), cell(orNot(p.Regions)), cell(orNot(rf)), p.Evidence, len(p.Files))
		}
		w.WriteString("\n")
		for _, p := range subs {
			if p.Note != "" {
				fmt.Fprintf(&w, "- **%s:** %s\n", p.Name, p.Note)
			}
		}
		w.WriteString("\n")
	}
	writeUnconfirmed(&w, inv)
	writeCustomerKey(&w, inv)
	if hs := outboundHosts(inv); len(hs) > 0 {
		w.WriteString("## Other hosts called from AI-related code: check whether prompts, tool input or model output reach them\n\n")
		w.WriteString("These hosts are not AI vendors in the scanner's table. An assistant or tool may still send customer data to them (for example a documentation search). List any that receive customer data.\n\n")
		writeEvidence(&w, inv, hs, 25)
		w.WriteString("\n")
	}
	var fw []Provider
	for _, p := range inv.Providers {
		if p.Kind == "framework" || p.Kind == "self-hosted" || IsLocal(p.ID) {
			fw = append(fw, p)
		}
	}
	if len(fw) > 0 {
		w.WriteString("## AI libraries and self-hosted models (run in your own infrastructure, not subprocessors by themselves)\n\n")
		for _, p := range fw {
			fmt.Fprintf(&w, "- %s (%s)\n", p.Name, mdPaths(p.Files))
		}
		w.WriteString("\n")
	}
	if pl := evidenceFor(inv, func(f Finding) bool { return f.Kind == "prompt-logging" }); len(pl) > 0 {
		w.WriteString("## Possible logging of prompts or model output by this application\n\n")
		writeEvidence(&w, inv, pl, 25)
		w.WriteString("\n")
	}
	if len(inv.Providers) > 0 {
		w.WriteString("## Evidence\n\n")
	}
	for _, p := range inv.Providers {
		fmt.Fprintf(&w, "### %s (%s)\n\n", p.Name, tierLabel(p.Tier))
		ev := evidenceFor(inv, func(f Finding) bool { return f.Provider == p.ID })
		sort.SliceStable(ev, func(a, b int) bool { return evRank(ev[a]) < evRank(ev[b]) }) // product calls first (bench R5)
		writeEvidence(&w, inv, ev, 25)
		w.WriteString("\n")
	}
	w.WriteString("## Change log\n\nRun `diasso-scan --diff <previous ai-subprocessors.json>` on each release to list added and removed providers (for 30-day subprocessor change notices).\n")
	_, err := io.WriteString(out, w.String())
	return err
}

// evRank orders a vendor's evidence for a reviewer: product client calls
// first, then request URLs (a billing-link table or proxy allowlist can be a
// URL row; run 10 AA5), other product rows, model ids, then dev-only rows.
func evRank(f Finding) int {
	switch {
	case f.Dev:
		return 4
	case f.Kind == "vendor-call" || f.Kind == "call" || f.liteRoute || f.lcRoute || f.pydRoute || f.msRoute: // a routed model id is the call's evidence
		return 0
	case f.Kind == "endpoint":
		return 1
	case f.Kind == "model":
		return 3
	}
	return 2
}

func writeEvidence(w *strings.Builder, inv *Inventory, fs []Finding, max int) {
	base := blobURL(inv)
	for i, f := range fs {
		if i == max {
			fmt.Fprintf(w, "- ... and %d more in ai-subprocessors.json\n", len(fs)-max)
			return
		}
		tag := ""
		if f.Dev {
			tag = " (dev-only)" // examples, docs, scripts, evals, CI: sample code, not the product
		}
		fmt.Fprintf(w, "- %s %s%s\n", ref(f, base), describe(f), tag)
	}
}

type qa struct {
	id, q, answer, status string
	ev                    []Finding
}

const (
	stCode   = "Evidence in code"
	stPart   = "Partly from code: needs policy answer"
	stPolicy = "Needs policy answer"
	stNone   = "Not detected by scan: needs policy answer"
)

// personalData are the data categories that count as personal or sensitive.
var personalData = []string{"email addresses", "phone numbers", "health information", "government identifiers", "payment data", "HR / candidate data", "audio / transcripts", "images"}

// WriteQuestionnaire writes draft answers keyed by the AI questionnaire bank
// ids (AI-01..AI-80): every scan-answerable row, plus the scan+policy rows the
// code can partly answer.
func WriteQuestionnaire(out io.Writer, inv *Inventory) error {
	subs := subprocessors(inv)
	// Only providers called in code make a "yes" answer; the rest is listed in the
	// "check these" section.
	tier, subIDs := map[string]string{}, map[string]bool{}
	for _, p := range inv.Providers {
		tier[p.ID] = p.Tier
		subIDs[p.ID] = p.Subprocessor
	}
	names := func(keep func(Provider) bool) []string {
		var s []string
		for _, p := range inv.Providers {
			if p.Tier == TierCalled && keep(p) {
				s = append(s, p.Name)
			}
		}
		return s
	}
	isKind := func(ks ...string) func(Provider) bool {
		return func(p Provider) bool { return contains(ks, p.Kind) }
	}
	ev := func(keep func(Finding) bool) []Finding {
		return evidenceFor(inv, func(f Finding) bool {
			if f.Dev && !repoLevel[f.Kind] {
				return false
			}
			// Declared deps and env names stay (supply chain, key storage).
			if tier[f.Provider] == TierMentioned && f.Kind != "dependency" && f.Kind != "env" {
				return false
			}
			return keep(f)
		})
	}
	kind := func(ks ...string) func(Finding) bool { return func(f Finding) bool { return contains(ks, f.Kind) } }
	flag := func(fl ...string) func(Finding) bool { return func(f Finding) bool { return hasFlag(f, fl...) } }
	provKind := func(ks ...string) func(Finding) bool {
		return func(f Finding) bool { return f.Provider != "" && contains(ks, kindOf(f.Provider)) }
	}
	per := func(get func(Provider) []string) []string {
		var s []string
		for _, p := range subs {
			if v := get(p); len(v) > 0 {
				s = append(s, p.Name+": "+strings.Join(v, ", "))
			}
		}
		return s
	}
	pick := func(found bool, yes, no string) string {
		if found {
			return yes
		}
		return no
	}
	var qs []qa
	q := func(id, question, answer, status string, e []Finding) {
		qs = append(qs, qa{id, question, answer, status, e})
	}

	// absent words a negative: the scan not matching a pattern is not proof.
	absent := func(what string) string {
		return "Not detected by the scan: " + what + ". The scan only recognizes known code patterns, so confirm before answering no."
	}
	st := func(found bool, ifFound string) string {
		if found {
			return ifFound
		}
		return stNone
	}

	// Inventory
	calls := ev(kind("call"))
	var feats []string
	seen := map[string]bool{}
	for _, c := range calls {
		k := mdCode(c.File) + " (" + c.Purpose + ")"
		if !seen[k] {
			seen[k] = true
			feats = append(feats, k)
		}
	}
	q("AI-01", "Does your product use AI/ML or generative AI features? List each AI feature.",
		pick(len(subs) > 0 || len(calls) > 0, "Yes. AI call sites by module: "+orNone(feats, "none recognized (providers are referenced, but no call shape was recognized)")+". Name each product feature in your own words.",
			absent("no AI provider or AI call")), st(len(subs) > 0 || len(calls) > 0, stPart), calls)
	q("AI-02", "Provide an inventory of AI systems/models used: provider, model name/version, purpose.",
		orNone(per(func(p Provider) []string {
			if p.Kind != "llm" {
				return nil
			}
			ep := "SDK default endpoint"
			if len(p.Endpoints) > 0 {
				ep = "endpoints " + strings.Join(p.Endpoints, ", ")
			}
			return []string{"models " + orNot(p.Models), "purpose " + strings.Join(p.Purposes, "; "), ep}
		}), absent("no AI model provider")), st(len(subs) > 0, stCode), ev(func(f Finding) bool { return f.Kind == "model" || (f.Kind == "call" && f.Model != "") }))
	ftEv := ev(flag("fine-tune-upload", "file-upload:fine-tune"))
	q("AI-03", "Do you develop/train your own models, fine-tune third-party models, or only call third-party models via API?",
		pick(len(ftEv) > 0, "The code creates fine-tuning jobs or uploads fine-tuning files (see evidence). State what data goes into them.",
			"Fine-tuning or training jobs: "+absent("none")+pick(len(subs) > 0 || len(calls) > 0, " The models found are called through APIs.", ""))+pick(len(names(isKind("self-hosted"))) > 0, " It also runs self-hosted models (see AI-06).", ""), stPart, ftEv)
	toolEv := ev(func(f Finding) bool {
		return hasFlag(f, "tool-calling", "no-approval") || f.Kind == "mcp" || f.Kind == "approval-gate" || f.Kind == "tool-definition"
	})
	q("AI-05", "Do you use AI agents that can take actions (call tools/APIs, write data) on behalf of users?",
		pick(len(toolEv) > 0, "Yes: the code defines tools, passes tool / function definitions or uses MCP (see evidence). Describe what each tool can change and the limits on it.",
			absent("no tool definitions, function calling or MCP")), st(len(toolEv) > 0, stCode), toolEv)
	sh := names(isKind("self-hosted"))
	q("AI-06", "Do you use open-source models or self-hosted inference? Where are they hosted?",
		pick(len(sh) > 0, "Yes: "+strings.Join(sh, ", ")+". State where these run (your cloud account and region).", absent("no self-hosted inference")), st(len(sh) > 0, stCode), ev(provKind("self-hosted")))
	anchors := ev(func(f Finding) bool {
		return f.Provider != "" && subIDs[f.Provider] && contains([]string{"import", "endpoint", "vendor-call", "dependency"}, f.Kind)
	})
	var check []string
	for _, p := range unconfirmed(inv) {
		check = append(check, unconfirmedLine(p))
	}
	checkTxt := pick(len(check) > 0, " Found in code but not called in code, check each: "+strings.Join(check, "; ")+".", "")
	var ckNames []string
	for _, p := range customerKey(inv) {
		ckNames = append(ckNames, p.Name)
	}
	checkTxt += pick(len(ckNames) > 0, " Providers customers connect with their own keys (their agreement, not your subprocessors): "+strings.Join(ckNames, "; ")+".", "")
	if hs := outboundHosts(inv); len(hs) > 0 {
		var h []string
		for _, f := range hs[:min(len(hs), 10)] {
			h = append(h, f.Match)
		}
		checkTxt += " Other hosts called from AI-related code (check whether they receive customer data): " + strings.Join(h, ", ") + "."
	}
	q("AI-08", "List all AI subprocessors (model/inference providers, AI vendors) that process customer data.",
		pick(len(subs) > 0, strings.Join(names(func(p Provider) bool { return p.Subprocessor && isKind("llm", "web", "vector-db", "observability")(p) }), "; ")+". Add the legal entity and country for each; confirm nothing outside this repository sends data to AI vendors.",
			pick(len(check) > 0, "No AI provider is called in product code.", absent("no AI subprocessor")))+checkTxt,
		pick(len(subs) > 0, stCode, pick(len(check) > 0, stPart, stNone)), anchors)
	gw := names(func(p Provider) bool {
		return contains([]string{"openrouter", "helicone", "litellm", "vercel-ai-gateway"}, p.ID)
	})
	routeEv := ev(func(f Finding) bool {
		return f.Kind == "routing" || contains([]string{"openrouter", "helicone", "litellm", "vercel-ai-gateway"}, f.Provider)
	})
	q("AI-09", "Do any AI subprocessors route requests to further providers (fourth parties, e.g. via gateways or routers)?",
		pick(len(gw) > 0 || len(routeEv) > 0, "Gateways / routers / fallback chains found: "+orNone(gw, "fallback configuration only")+". A gateway forwards prompts to the upstream vendor of each model it routes to; list those vendors.",
			absent("no gateway, router or fallback list"))+cloudHosted(names(isKind("llm"))), st(len(gw) > 0 || len(routeEv) > 0, stCode), routeEv)
	q("AI-10", "Do you notify customers before adding or changing AI subprocessors? How much notice?",
		"State your notice period. `diasso-scan --diff` lists AI providers added or removed since the previous run, so a change can be caught before release.", stPolicy, nil)

	// Data flow
	fields := ev(kind("prompt-field"))
	var fieldNames []string
	for _, f := range fields {
		fieldNames = addU(fieldNames, f.Match)
	}
	q("AI-14", "What customer data is sent to AI models (data categories/fields) for each feature?",
		"Fields interpolated into prompts: "+orNone(fieldNames, "none recognized")+". Categories guessed from names at call sites: "+orNone(per(func(p Provider) []string { return p.DataCategories }), "not inferable")+". Confirm against your data map.", stPart,
		ev(func(f Finding) bool { return f.Kind == "prompt-field" || (f.Kind == "call" && len(f.Data) > 0) }))
	var pii []string
	for _, p := range subs {
		for _, d := range p.DataCategories {
			if contains(personalData, d) {
				pii = addU(pii, d)
			}
		}
	}
	q("AI-15", "Is personal data (PII) or sensitive data sent to AI providers? Which categories?",
		pick(len(pii) > 0, "Variable names at AI call sites suggest: "+strings.Join(pii, ", ")+". Free text typed by users can contain personal data too.",
			"No personal-data field names were recognized at AI call sites, but free text typed by users can still contain personal data."), stPart,
		ev(func(f Finding) bool {
			for _, d := range f.Data {
				if contains(personalData, d) {
					return true
				}
			}
			return false
		}))
	red := ev(kind("redaction"))
	q("AI-16", "Do you redact, mask or minimize data before sending it to AI models?",
		pick(len(red) > 0, "Redaction / anonymization code was found in AI-related files (see evidence). Confirm it runs before every AI call listed in AI-01 and that it targets personal data, not only secrets.",
			absent("no redaction or anonymization step")), st(len(red) > 0, stPart), red)
	retr := ev(func(f Finding) bool { return f.Kind == "call" && f.Purpose == "retrieval" })
	var unscoped []Finding
	for _, r := range retr {
		if !contains(r.Flags, "tenant-scoped") {
			unscoped = append(unscoped, r)
		}
	}
	q("AI-17", "Is data from one customer ever used in prompts or context for another customer (tenant isolation)?",
		pick(len(retr) > 0, fmt.Sprintf("%d retrieval calls found; %d pass no tenant / namespace filter in the call itself (see evidence). Check those for tenant scoping elsewhere.", len(retr), len(unscoped)),
			absent("no retrieval from a hosted vector store")+" Context assembled from your own database needs a tenant-scoping review."), st(len(retr) > 0, stPart), retr)
	vdb := names(isKind("vector-db"))
	q("AI-18", "Do you use retrieval (RAG)/vector stores? Where are embeddings stored and how are they protected?",
		pick(len(vdb) > 0, "Vector stores: "+strings.Join(vdb, ", ")+". Self-hostable stores are subprocessors only on their cloud offering"+pick(contains(vdb, byID["pgvector"].Name), "; pgvector runs inside your own Postgres.", "."),
			absent("no vector database (in-process stores such as FAISS are not detected)")), st(len(vdb) > 0, stCode),
		ev(func(f Finding) bool {
			return provKind("vector-db")(f) || (f.Kind == "call" && f.Purpose == "embeddings")
		}))

	// Training and retention
	q("AI-21", "Is customer data (inputs or outputs) used to train or improve your or your providers' models?",
		pick(len(ftEv) > 0, "The code uploads data for fine-tuning (see AI-03). State whether customer data is included.",
			"Training or fine-tuning uploads: "+absent("none"))+" Whether each provider trains on API data is set by its terms and your account settings, which code cannot show.", stPart, ftEv)
	fb := ev(flag("feedback-to-vendor"))
	q("AI-23", "Do you use customer feedback (thumbs up/down, edits) on AI outputs? Is it shared with providers?",
		pick(len(fb) > 0, "Feedback is sent to an AI vendor (see evidence).", absent("no call that sends feedback to an AI vendor")), st(len(fb) > 0, stCode), fb)
	q("AI-25", "How long do AI providers retain prompts and outputs? Do you use zero data retention (ZDR)?",
		"Retention-related requests in code: "+orNone(flagSummary(subs, retentionFlags), "none detected")+". Code shows what was requested, not what the vendor kept; ZDR is an account-level agreement, so answer from your contracts.", stPart,
		ev(func(f Finding) bool { return hasFlag(f, retentionFlags...) }))
	plEv := ev(func(f Finding) bool { return f.Kind == "prompt-logging" || provKind("observability")(f) })
	obs := names(isKind("observability"))
	q("AI-27", "Do you log full prompts and responses? Where, for how long, and who can access them?",
		pick(len(ev(func(f Finding) bool { return f.Kind == "prompt-logging" && !contains(f.Flags, "trace") })) > 0, "Some logger calls include prompt, message or completion variables (see evidence). ", "Logger calls that include prompt or output variables: not detected by the scan. ")+
			pick(len(ev(func(f Finding) bool { return f.Kind == "prompt-logging" && contains(f.Flags, "trace") })) > 0, "Prompts or outputs are put on trace spans or AI telemetry (see evidence). ", "")+
			pick(len(obs) > 0, "LLM tracing vendors that receive prompts and outputs: "+strings.Join(obs, ", ")+". ", "")+"State log retention and access.", stPart, plEv)

	// Residency, security
	q("AI-29", "In which regions are AI requests processed? Can you guarantee data residency (e.g. EU)?",
		"Regions set in code: "+orNone(per(func(p Provider) []string { return p.Regions }), "none detected")+". Endpoints in code: "+orNone(per(func(p Provider) []string { return p.Endpoints }), "none (SDK defaults)")+". Providers without a region in code use their default processing locations (often the US); check each provider's data residency terms.", stPart,
		ev(func(f Finding) bool { return f.Region != "" || f.Kind == "endpoint" }))
	envs := ev(func(f Finding) bool {
		return f.Kind == "env" && (strings.Contains(f.Match, "KEY") || strings.Contains(f.Match, "TOKEN"))
	})
	keys := ev(kind("hardcoded-key"))
	sm := ev(kind("secret-manager"))
	var dbk []Finding // key-named DB columns count only in a repo that uses an AI vendor
	for _, p := range inv.Providers {
		if p.Kind != "framework" && p.Kind != "self-hosted" && !IsLocal(p.ID) {
			// One row per column: an ORM schema (.prisma, models.py) before the SQL
			// migrations generated from it (leads QA: trigger.dev listed apiKey twice).
			all := ev(kind("db-key-column"))
			sort.SliceStable(all, func(a, b int) bool {
				return !strings.HasSuffix(all[a].File, ".sql") && strings.HasSuffix(all[b].File, ".sql")
			})
			seen := map[string]bool{}
			for _, f := range all {
				if col, _, _ := strings.Cut(f.Match, " "); !seen[col] {
					seen[col] = true
					dbk = append(dbk, f)
				}
			}
			break
		}
	}
	dbText := ""
	if len(dbk) > 0 {
		var at []string
		for _, f := range dbk[:min(len(dbk), 8)] {
			at = append(at, fmt.Sprintf("`%s:%d` %s", f.File, f.Line, f.Match))
		}
		dbText = fmt.Sprintf("; provider key stored in a database column (plain field), %d column(s): %s. Confirm these are encrypted at rest and who can read them", len(dbk), strings.Join(at, ", "))
	}
	q("AI-32", "How are AI provider API keys stored, scoped, and rotated?",
		fmt.Sprintf("Keys are read from %d environment-variable references; %s; %s%s. Rotation and per-environment scoping need a policy answer.", len(envs),
			pick(len(sm) > 0, "secret-manager calls found", "no secret-manager call detected"),
			pick(len(keys) > 0, fmt.Sprintf("%d provider-format key literals are hard-coded (values not shown; rotate them)", len(keys)), "no hard-coded provider key detected"), dbText), stPart,
		append(append(append(keys, dbk...), sm...), envs...))
	sinks := ev(kind("unsafe-output-sink"))
	q("AI-35", "How do you validate or sanitize AI outputs before they are displayed or acted on (insecure output handling)?",
		pick(len(sinks) > 0, "Raw-HTML or code-execution sinks appear in AI-related files (see evidence); check whether model output reaches them.",
			absent("no raw-HTML rendering or code-execution sink in AI-related files (UI files that render output elsewhere are not traced)")), st(len(sinks) > 0, stPart), sinks)
	q("AI-36", "Can AI features access data or systems beyond the requesting user's permissions?",
		pick(len(toolEv) > 0, "Models can use tools (see AI-05); check each tool runs with the requesting user's permissions.", "Tool use: "+absent("none"))+
			pick(len(retr) > 0, fmt.Sprintf(" %d of %d retrieval calls show no tenant filter in the call (see AI-17).", len(unscoped), len(retr)), ""), st(len(toolEv) > 0 || len(retr) > 0, stPart), append(append([]Finding{}, toolEv...), unscoped...))
	deps := ev(func(f Finding) bool { return f.Kind == "dependency" })
	q("AI-39", "Are AI libraries/SDKs and models tracked for vulnerabilities (AI supply chain)?",
		fmt.Sprintf("%d AI SDK dependency declarations; lockfiles: %s; dependency updater config: %s.", len(deps),
			pick(len(ev(kind("lockfile"))) > 0, "yes", "none found"), pick(len(ev(kind("dependency-updater"))) > 0, "yes", "none found (it may be configured outside the repo)")), stPart,
		ev(kind("dependency", "lockfile", "dependency-updater")))
	mcp := ev(kind("mcp"))
	q("AI-40", "Do you use third-party plugins, MCP servers or connectors in the product's AI features?",
		pick(len(mcp) > 0, "MCP use was found (see evidence). List each MCP server and who operates it.", absent("no MCP client, server or plugin configuration")), st(len(mcp) > 0, stCode), mcp)
	audit := ev(func(f Finding) bool { return f.Kind == "audit-log" || hasFlag(f, "end-user-id") })
	q("AI-42", "Are AI actions and decisions logged in a way that is auditable and attributable to a user?",
		pick(len(audit) > 0, "Audit calls or end-user ids appear at AI call sites (see evidence).", absent("no audit-log call or end-user id in AI-related code")), st(len(audit) > 0, stPart), audit)
	gates := ev(kind("approval-gate"))
	q("AI-56", "Is human review required before AI output is used or sent externally?",
		pick(len(gates) > 0, "Approval / human-in-the-loop checks exist in code (see evidence). ", "Approval steps: not detected by the scan. ")+"Whether output is auto-sent is not traced; describe the workflow.", st(len(gates) > 0, stPart), gates)
	ks := ev(kind("kill-switch"))
	q("AI-61", "Can you disable AI features or a specific provider quickly in an emergency (kill switch)?",
		pick(len(ks) > 0, "AI enable/disable flags exist (see evidence). State who can flip them and how fast it takes effect.", absent("no AI feature flag or kill switch (a flag service outside the code would not show)")), st(len(ks) > 0, stCode), ks)
	co := ev(kind("codeowners"))
	q("AI-72", "Is AI-generated code reviewed before it reaches production?",
		pick(len(co) > 0, "A CODEOWNERS file exists. ", "No CODEOWNERS file found. ")+"Branch protection and required reviews are repository settings, not code; confirm them in GitHub.", stPart, co)
	q("AI-75", "Are destructive or high-impact agent actions gated by human approval?",
		pick(len(toolEv) == 0, "Tool use: "+absent("none"), pick(len(ev(flag("no-approval"))) > 0, "Some MCP tools are configured with require_approval \"never\" (see evidence).", "Tools exist; approval checks found: "+fmt.Sprint(len(gates))+". Review each write/delete tool.")), st(len(toolEv) > 0, stPart),
		append(ev(flag("no-approval")), gates...))
	files := ev(flag("file-or-image-input", "file-upload", "file-upload:vision", "file-upload:user_data", "file-upload:assistants"))
	q("AI-76", "Do AI features process attachments, images or files? Which formats and where?",
		pick(len(files) > 0, "Yes: files or images are sent to AI providers at the call sites in the evidence.", absent("no file or image input to AI calls")), st(len(files) > 0, stCode), files)
	sp := ev(kind("system-prompt"))
	q("AI-78", "Are system prompts and AI configuration protected from disclosure or tampering?",
		pick(len(sp) > 0, "System prompts are defined in source code (see evidence), so changes go through code review.", "System prompts in code: not detected by the scan; prompts may be loaded from a database or files.")+" Describe who can change prompts in production.", stPart, sp)
	cons := ev(kind("consumer-endpoint"))
	q("AI-80", "Do you use AI providers' consumer endpoints or free tiers anywhere in production?",
		pick(len(cons) > 0, "Consumer (non-API) endpoints or unofficial clients were found (see evidence); these are not covered by API data terms.", "Consumer endpoints: not detected by the scan.")+" Whether a free API tier is used is a billing setting; some free tiers have different data-use terms.", stPart, cons)

	var w strings.Builder
	header(&w, inv, "AI questionnaire draft")
	w.WriteString("Question ids follow the Diasso AI questionnaire bank. Rows not listed here need a policy document or a human answer. Answers use only providers called in product code (a client built or a request made); the others are listed at the end.\n\n")
	for _, x := range qs {
		if x.status == stNone && undetermined(inv) {
			x.answer = notDetermined
		}
		fmt.Fprintf(&w, "## %s. %s\n\n**Draft answer:** %s\n\n**Status:** %s\n\n", x.id, x.q, x.answer, x.status)
		if len(x.ev) > 0 {
			w.WriteString("**Evidence:**\n\n")
			writeEvidence(&w, inv, x.ev, 10)
			w.WriteString("\n")
		}
	}
	writeUnconfirmed(&w, inv)
	_, err := io.WriteString(out, w.String())
	return err
}

// cloudHosted notes the clouds that serve third-party models (AI-09).
func cloudHosted(llms []string) string {
	var c []string
	for _, n := range llms {
		if n == "Amazon Bedrock" || n == "Google Vertex AI" || n == "Azure OpenAI / Azure AI Foundry" {
			c = append(c, n)
		}
	}
	if len(c) == 0 {
		return ""
	}
	return " Models built by other companies run inside the cloud provider's own infrastructure on: " + strings.Join(c, ", ") + "."
}

func orNone(s []string, none string) string {
	if len(s) == 0 {
		return none
	}
	return strings.Join(s, "; ")
}

func flagSummary(subs []Provider, keep []string) []string {
	var out []string
	for _, p := range subs {
		var fl []string
		for _, f := range p.Flags {
			if contains(keep, f) {
				fl = append(fl, ft(f))
			}
		}
		if len(fl) > 0 {
			out = append(out, p.Name+": "+strings.Join(fl, ", "))
		}
	}
	return out
}

// Change is one provider added or removed between two inventories.
type Change struct {
	Op       string // "added" | "removed" | "models" | "added-customer-key" | "removed-customer-key"
	Provider Provider
	Models   []string // for "models": "+id" / "-id"
	// Reclassified: an added provider whose evidence (file and match) was all
	// in the baseline under another provider, with a different rules version:
	// a scanner rule change, not a code change. --fail-on-added ignores it.
	Reclassified bool
}

// OpText is the change as printed: "added (customer-key)".
func (c Change) OpText() string {
	if c.Reclassified {
		return c.Op + " (scanner update)"
	}
	if op, ok := strings.CutSuffix(c.Op, "-customer-key"); ok {
		return op + " (customer-key)"
	}
	return c.Op
}

// Diff lists subprocessors (and unlisted endpoints) added or removed, model
// changes for kept ones, and customer-key providers added or removed as a
// separate class: a vendor moving between the two shows as removed from one
// and added to the other, so a tier change never passes --fail-on-added
// silently.
func Diff(old, cur *Inventory) []Change {
	idx := func(inv *Inventory, ck bool) map[string]Provider {
		m := map[string]Provider{}
		for _, p := range inv.Providers {
			if p.ID == "endpoint:config" { // id before v0.1.6
				p.ID = configEndpoint
			}
			if ck && p.Tier == TierCustomerKey || !ck && (p.Subprocessor || p.Tier == TierUnlisted) {
				m[p.ID] = p
			}
		}
		return m
	}
	// QA-1219 M6: with another rules version, an added provider whose every
	// finding (file and match) was already in the baseline, credited to
	// another provider or to none, comes from a rule change, not a code change.
	var oldEv map[[2]string]bool
	if old.RulesVersion != cur.RulesVersion {
		oldEv = map[[2]string]bool{}
		for _, f := range old.Findings {
			oldEv[[2]string{f.File, f.Match}] = true
		}
	}
	reclassified := func(id string) bool {
		n := 0
		for _, f := range cur.Findings {
			if f.Provider == id {
				if !oldEv[[2]string{f.File, f.Match}] {
					return false
				}
				n++
			}
		}
		return n > 0
	}
	var out []Change
	for _, ck := range []bool{false, true} {
		suf := ""
		if ck {
			suf = "-customer-key"
		}
		o, c := idx(old, ck), idx(cur, ck)
		for id, p := range c {
			op, ok := o[id]
			if !ok {
				out = append(out, Change{Op: "added" + suf, Provider: p, Reclassified: oldEv != nil && reclassified(id)})
				continue
			}
			var ms []string
			for _, m := range p.Models {
				if !contains(op.Models, m) {
					ms = append(ms, "+"+m)
				}
			}
			for _, m := range op.Models {
				if !contains(p.Models, m) {
					ms = append(ms, "-"+m)
				}
			}
			if len(ms) > 0 && !ck {
				out = append(out, Change{Op: "models", Provider: p, Models: ms})
			}
		}
		for id, p := range o {
			if _, ok := c[id]; !ok {
				out = append(out, Change{Op: "removed" + suf, Provider: p})
			}
		}
	}
	sort.Slice(out, func(a, b int) bool {
		if out[a].Op != out[b].Op {
			return out[a].Op < out[b].Op
		}
		return out[a].Provider.Name < out[b].Provider.Name
	})
	return out
}

// clientConfirms is on every report: the scan points, the client decides.
const clientConfirms = "The client confirms the final subprocessor list; this report points to evidence."

// WriteChanges writes ai-subprocessors-changes.md.
func WriteChanges(out io.Writer, old, cur *Inventory, ch []Change) error {
	var w strings.Builder
	fmt.Fprintf(&w, "# AI subprocessor changes: %s\n\n", title(cur))
	fmt.Fprintf(&w, "Compared commit `%s` with `%s`.\n\n%s\n\n", orDash(old.Commit), orDash(cur.Commit), clientConfirms)
	if n := VersionNote(old, cur); n != "" {
		fmt.Fprintf(&w, "**Note:** %s\n\n", n)
	}
	if len(ch) == 0 {
		w.WriteString("No AI subprocessor was added or removed.\n")
	}
	for _, c := range ch {
		if c.Reclassified {
			fmt.Fprintf(&w, "- **Reclassified by a scanner update:** %s (%s). Its evidence was already in the baseline under another name: %s. No code change; check it and refresh the baseline.\n", c.Provider.Name, c.OpText(), mdPaths(c.Provider.Files))
			continue
		}
		switch c.Op {
		case "added":
			fmt.Fprintf(&w, "- **Added:** %s (%s). Evidence: %s. If you promise customers notice of new subprocessors, send it before this ships.\n", c.Provider.Name, strings.Join(c.Provider.Purposes, "; "), mdPaths(c.Provider.Files))
		case "removed":
			fmt.Fprintf(&w, "- **Removed:** %s.\n", c.Provider.Name)
		case "models":
			fmt.Fprintf(&w, "- **Models changed** for %s: %s.\n", c.Provider.Name, strings.Join(c.Models, ", "))
		case "added-customer-key":
			fmt.Fprintf(&w, "- **Added (customer-key):** %s. Evidence: %s. The code builds its client only with a key passed in at run time; confirm your service never calls it with your own key, or treat it as a new subprocessor.\n", c.Provider.Name, mdPaths(c.Provider.Files))
		case "removed-customer-key":
			fmt.Fprintf(&w, "- **Removed (customer-key):** %s.\n", c.Provider.Name)
		}
	}
	_, err := io.WriteString(out, w.String())
	return err
}

// VersionNote explains a rules version change between a baseline and this
// scan ("" when both use the same rules).
func VersionNote(old, cur *Inventory) string {
	if old.RulesVersion == cur.RulesVersion {
		return ""
	}
	v := func(inv *Inventory) string {
		s := "rules version " + strconv.Itoa(inv.RulesVersion)
		if inv.RulesVersion == 0 {
			s = "no rules version (before v0.2.0)"
		}
		if inv.ToolVersion != "" {
			s += ", " + inv.ToolVersion
		}
		return s
	}
	return fmt.Sprintf("the baseline was written by another scanner version (%s; this scan: %s). New rules can add or rename vendors without a code change. Vendors whose evidence was already in the baseline are marked as reclassified and do not fail --fail-on-added; any other addition still does. Refresh the baseline once you have checked the list.", v(old), v(cur))
}

func orDash(s string) string {
	if s == "" {
		return "-"
	}
	return s
}
