package scanner

import (
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

// The GitLab component (templates/diasso-scan.yml) in a merge request pipeline
// must read the baseline from the target branch, not from the MR, and pass
// --fail-on-added so exit 3 fails the job. A fake `go` installs a fake
// diasso-scan that prints the baseline it was given and exits 3.
func TestGitLabComponentMRBaseline(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the component script is POSIX sh")
	}
	if _, err := exec.LookPath("git"); err != nil {
		t.Skip("git not installed")
	}
	p := filepath.Join("..", "..", "templates", "diasso-scan.yml")
	if _, err := os.Stat(p); err != nil { // private repo layout
		p = filepath.Join("..", "..", "public", "diasso-scan", "templates", "diasso-scan.yml")
	}
	y, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	_, body, _ := strings.Cut(string(y), "  script:\n    - |\n")
	body, _, _ = strings.Cut(body, "\n  artifacts:")
	var script []string
	for _, l := range strings.Split(body, "\n") {
		script = append(script, strings.TrimPrefix(l, "      "))
	}

	dir, _ := filepath.EvalSymlinks(t.TempDir())
	ws, bin := filepath.Join(dir, "ws"), filepath.Join(dir, "bin")
	os.MkdirAll(filepath.Join(ws, ".gitlab"), 0o755)
	os.MkdirAll(bin, 0o755)
	write(t, bin, "go", `#!/bin/sh
cat > "$GOBIN/diasso-scan" <<'EOF'
#!/bin/sh
echo "args: $*"
[ "$1" = --version ] && exit 0
while [ $# -gt 0 ]; do [ "$1" = --diff ] && cat "$2"; shift; done
exit 3
EOF
chmod +x "$GOBIN/diasso-scan"
`)
	os.Chmod(filepath.Join(bin, "go"), 0o755)
	env := []string{"PATH=" + bin + ":" + os.Getenv("PATH"), "HOME=" + dir, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_AUTHOR_NAME=t", "GIT_AUTHOR_EMAIL=t@example.com", "GIT_COMMITTER_NAME=t", "GIT_COMMITTER_EMAIL=t@example.com"}
	git := func(args ...string) {
		c := exec.Command("git", args...)
		c.Dir, c.Env = ws, env
		if b, err := c.CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, b)
		}
	}
	git("init", "-q", "-b", "main")
	write(t, ws, ".gitlab/ai-subprocessors.json", "BASE-BRANCH-BASELINE\n")
	git("add", ".")
	git("commit", "-qm", "base")
	git("remote", "add", "origin", ws)
	git("checkout", "-qb", "mr")
	write(t, ws, ".gitlab/ai-subprocessors.json", "MR-EDITED-BASELINE\n")
	git("commit", "-qam", "mr edits the baseline")

	cmd := exec.Command("sh", "-c", strings.Join(script, "\n"))
	cmd.Dir = ws
	cmd.Env = append(env, "CI_PROJECT_DIR="+ws, "CI_PROJECT_ID=1", "CI_SERVER_HOST=gitlab.example.com", "CI_PROJECT_PATH=o/r",
		"CI_COMMIT_SHA=abc", "CI_MERGE_REQUEST_TARGET_BRANCH_NAME=main", "DS_VERSION=v0.5.5", "DS_PATH=.",
		"DS_BASELINE=.gitlab/ai-subprocessors.json", "DS_FAIL_ON_ADDED=true", "DS_REQUIRE_BASELINE=false", "DS_CYCLONEDX=false")
	b, err := cmd.CombinedOutput()
	out := string(b)
	var ee *exec.ExitError
	if !errors.As(err, &ee) || ee.ExitCode() != 3 {
		t.Fatalf("want exit 3 from the scanner, got %v\n%s", err, out)
	}
	for _, want := range []string{"BASE-BRANCH-BASELINE", "--fail-on-added", "--repo gitlab.example.com/o/r"} {
		if !strings.Contains(out, want) {
			t.Errorf("output lacks %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "MR-EDITED-BASELINE") {
		t.Errorf("the MR's own baseline was used:\n%s", out)
	}
}
