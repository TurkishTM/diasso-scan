package scanner

import (
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// runActionStep runs the "Inventory AI providers" bash step of
// action.yml with a fake diasso-scan and a fake gh on PATH.
// gh404 lists the gh api path prefixes that answer HTTP 404.
func runActionStep(t *testing.T, env map[string]string, gh404 ...string) (out, ghOut string, err error) {
	t.Helper()
	if runtime.GOOS == "windows" { // Git Bash would get a Windows PATH joined with ':'
		t.Skip("this harness builds a Unix PATH for bash; the step is tested on Linux and macOS")
	}
	for _, b := range []string{"bash", "jq"} {
		if _, e := exec.LookPath(b); e != nil {
			t.Skip(b + " not installed")
		}
	}
	y, e := os.ReadFile(filepath.Join("..", "..", "action.yml"))
	if e != nil {
		t.Fatal(e)
	}
	_, body, _ := strings.Cut(string(y), "id: inv")
	_, body, _ = strings.Cut(body, "run: |\n")
	body, _, _ = strings.Cut(body, "\n    - uses:")
	var script []string
	for _, l := range strings.Split(body, "\n") {
		script = append(script, strings.TrimPrefix(l, "        "))
	}

	dir, _ := filepath.EvalSymlinks(t.TempDir()) // macOS: /var -> /private/var, as bash's $PWD sees it
	ws, tmp, bin := filepath.Join(dir, "ws"), filepath.Join(dir, "tmp"), filepath.Join(dir, "bin")
	for _, d := range []string{ws, tmp, bin} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			t.Fatal(err)
		}
	}
	fake := "#!/bin/sh\nexit 0\n"
	if env["diasso"] != "" { // a fake diasso script body
		fake = env["diasso"]
	}
	write(t, tmp, "diasso-scan-cli", fake)
	var cases []string
	for _, p := range gh404 {
		cases = append(cases, "  *\""+p+"\"*) echo 'gh: Not Found (HTTP 404)' >&2; exit 1 ;;")
	}
	write(t, bin, "gh", "#!/bin/bash\ncase \"$*\" in\n"+strings.Join(cases, "\n")+"\nesac\necho '{}'\n")
	for _, f := range []string{filepath.Join(tmp, "diasso-scan-cli"), filepath.Join(bin, "gh")} {
		os.Chmod(f, 0o755)
	}
	ghOut = filepath.Join(dir, "gh_output")
	cmd := exec.Command("bash", "--noprofile", "--norc", "-eo", "pipefail", "-c", strings.Join(script, "\n"))
	cmd.Dir = ws
	cmd.Env = []string{"PATH=" + bin + ":" + os.Getenv("PATH"), "GITHUB_WORKSPACE=" + ws, "RUNNER_TEMP=" + tmp,
		"GITHUB_OUTPUT=" + ghOut, "GITHUB_STEP_SUMMARY=" + filepath.Join(dir, "summary"), "GITHUB_REPOSITORY=o/r", "GITHUB_SHA=abc", "IN_PATH=."}
	for k, v := range env {
		if k == "diasso" {
			continue
		}
		if k == "symlink" {
			os.Mkdir(filepath.Join(dir, "target"), 0o755)
			os.Symlink(filepath.Join(dir, "target"), filepath.Join(ws, v))
			continue
		}
		cmd.Env = append(cmd.Env, k+"="+v)
	}
	b, err := cmd.CombinedOutput()
	g, _ := os.ReadFile(ghOut)
	return string(b), string(g), err
}

// act/: a committed `ai-inventory -> ../target` symlink with out=ai-inventory/
// (trailing slash) must be refused, and no out= may reach the upload step.
func TestActionSymlinkTrailingSlash(t *testing.T) {
	for _, o := range []string{"ai-inventory/", "ai-inventory//", "ai-inventory/.", "./ai-inventory/"} {
		out, ghOut, err := runActionStep(t, map[string]string{"symlink": "ai-inventory", "IN_OUT": o})
		if err == nil || !strings.Contains(out, "is a symlink") || strings.Contains(ghOut, "out=") {
			t.Errorf("out=%q: want refusal and no output, got err=%v out=%q gh_output=%q", o, err, out, ghOut)
		}
	}
	// A real directory still works and is uploaded.
	out, ghOut, err := runActionStep(t, map[string]string{"IN_OUT": "reports/"})
	if err != nil || !strings.Contains(ghOut, "out=") || strings.HasSuffix(strings.TrimSpace(ghOut), "/") {
		t.Errorf("plain dir: err=%v out=%q gh_output=%q", err, out, ghOut)
	}
}

// The README badge counts only called-in-code vendors and links the public scan;
// a private repo links the scanner instead, and no report means no badge.
func TestActionBadge(t *testing.T) {
	fake := `#!/bin/sh
while [ "$1" != "--out" ]; do shift; done
mkdir -p "$2"
echo '{"providers":[{"tier":"called-in-code"},{"tier":"called-in-code"},{"tier":"mentioned"}]}' > "$2/ai-subprocessors.json"
`
	out, ghOut, err := runActionStep(t, map[string]string{"diasso": fake})
	want := "[![AI vendors: 2](https://img.shields.io/badge/AI%20vendors-2-blue)](https://diasso.dev/scan/?repo=o/r&src=badge)"
	if err != nil || !strings.Contains(out, "README badge: "+want) || !strings.Contains(ghOut, "badge="+want) {
		t.Errorf("public badge: err=%v out=%q gh_output=%q", err, out, ghOut)
	}
	ev := filepath.Join(t.TempDir(), "event.json")
	write(t, filepath.Dir(ev), "event.json", `{"repository":{"private":true}}`)
	out, _, err = runActionStep(t, map[string]string{"diasso": fake, "GITHUB_EVENT_PATH": ev})
	if err != nil || !strings.Contains(out, "AI%20vendors-2-blue)](https://github.com/diasso-dev/diasso-scan)") {
		t.Errorf("private repo must link the scanner: err=%v out=%q", err, out)
	}
	out, ghOut, err = runActionStep(t, nil)
	if err != nil || strings.Contains(out, "README badge") || strings.Contains(ghOut, "badge=") {
		t.Errorf("no report, no badge: err=%v out=%q gh_output=%q", err, out, ghOut)
	}
}

// The job summary ends with one star line when a vendor was found, never with none.
func TestActionStarLine(t *testing.T) {
	for n, want := range map[string]bool{`{"tier":"called-in-code"}`: true, `{"tier":"mentioned"}`: false} {
		fake := "#!/bin/sh\nwhile [ \"$1\" != \"--out\" ]; do shift; done\nmkdir -p \"$2\"\necho '{\"providers\":[" + n + "]}' > \"$2/ai-subprocessors.json\"\n"
		sum := filepath.Join(t.TempDir(), "summary")
		if _, _, err := runActionStep(t, map[string]string{"diasso": fake, "GITHUB_STEP_SUMMARY": sum}); err != nil {
			t.Fatal(err)
		}
		b, _ := os.ReadFile(sum)
		lines := strings.Split(strings.TrimSpace(string(b)), "\n")
		got := strings.Contains(lines[len(lines)-1], "a star on [diasso-dev/diasso-scan](https://github.com/diasso-dev/diasso-scan)")
		if got != want || strings.Count(string(b), "a star on") > 1 {
			t.Errorf("%s: want star line last=%v, summary:\n%s", n, want, b)
		}
	}
}

// M7: a 404 on the baseline is a first run only when the base branch is
// readable; a 404 on the branch too (no permission, bad ref) fails closed.
func TestActionBaseline404(t *testing.T) {
	pr := map[string]string{"IN_PREV": "ai-subprocessors.json", "IN_FAIL": "true", "GITHUB_BASE_REF": "main"}
	out, _, err := runActionStep(t, pr, "contents/ai-subprocessors.json")
	if err != nil || !strings.Contains(out, "first run") {
		t.Errorf("missing file on a readable branch = first run; err=%v out=%q", err, out)
	}
	out, _, err = runActionStep(t, pr, "contents/")
	if err == nil || !strings.Contains(out, "::error::could not read the baseline") {
		t.Errorf("404 on the branch must fail closed; err=%v out=%q", err, out)
	}
	pr["IN_REQUIRE"] = "true"
	out, _, err = runActionStep(t, pr, "contents/ai-subprocessors.json")
	if err == nil || !strings.Contains(out, "require-baseline") {
		t.Errorf("require-baseline: err=%v out=%q", err, out)
	}
}

// cyclonedx: true passes --cyclonedx and sets the output; off by default.
func TestActionCycloneDX(t *testing.T) {
	fake := `#!/bin/sh
for a; do [ "$a" = --cyclonedx ] && cdx=1; done
while [ "$1" != "--out" ]; do shift; done
mkdir -p "$2"
[ -n "$cdx" ] && echo '{}' > "$2/ai-bom.cdx.json"
exit 0
`
	_, ghOut, err := runActionStep(t, map[string]string{"diasso": fake, "IN_CDX": "true"})
	if err != nil || !strings.Contains(ghOut, "/ai-bom.cdx.json") {
		t.Errorf("cyclonedx on: err=%v gh_output=%q", err, ghOut)
	}
	_, ghOut, err = runActionStep(t, map[string]string{"diasso": fake})
	if err != nil || strings.Contains(ghOut, "cyclonedx=") {
		t.Errorf("cyclonedx off: err=%v gh_output=%q", err, ghOut)
	}
}
