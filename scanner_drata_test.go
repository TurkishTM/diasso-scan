package main

import (
	"bytes"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
)

const fakeDrataToken = "fake-drata-key-not-real-0000"

// fakeDrata is a local stand-in for the Drata v2 API. status maps
// "METHOD /path-prefix" to a list of status codes served in order (the last
// one repeats); anything unlisted answers 200/201.
type fakeDrata struct {
	mu      sync.Mutex
	status  map[string][]int
	reqs    []string          // "METHOD /path"
	bodies  map[string][]byte // last body per "METHOD /path"
	vendors string            // GET /vendors answer
}

func (f *fakeDrata) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	body, _ := io.ReadAll(r.Body)
	f.mu.Lock()
	defer f.mu.Unlock()
	key := r.Method + " " + r.URL.Path
	f.reqs = append(f.reqs, key)
	f.bodies[key] = body
	if r.Header.Get("Authorization") != "Bearer "+fakeDrataToken {
		w.WriteHeader(http.StatusUnauthorized)
		return
	}
	for k, codes := range f.status {
		if strings.HasPrefix(key, k) && len(codes) > 0 {
			code := codes[0]
			if len(codes) > 1 {
				f.status[k] = codes[1:]
			}
			if code != 0 {
				// A hostile or buggy server may echo the header back: the CLI must not print it.
				w.WriteHeader(code)
				w.Write([]byte(`{"message":"echo ` + r.Header.Get("Authorization") + `"}`))
				return
			}
		}
	}
	switch {
	case r.Method == http.MethodGet && strings.HasPrefix(r.URL.Path, "/custom-connections/"):
		w.Write([]byte(`{"id":42,"customResources":[{"id":7,"name":"AI vendors","deletedAt":null}]}`))
	case r.Method == http.MethodGet && r.URL.Path == "/vendors":
		w.Write([]byte(f.vendors))
	case r.Method == http.MethodPost:
		w.WriteHeader(http.StatusCreated)
		w.Write([]byte(`{}`))
	default:
		w.Write([]byte(`{}`))
	}
}

// pushFixture scans the python-app fixture and starts a fake Drata.
func pushFixture(t *testing.T, status map[string][]int) (*fakeDrata, string) {
	t.Helper()
	out := t.TempDir()
	if err := runScanner([]string{filepath.Join("internal", "scanner", "testdata", "python-app"), "--out", out, "--repo", "github.com/o/r", "--commit", "abc123"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	f := &fakeDrata{status: status, bodies: map[string][]byte{},
		vendors: `{"data":[{"id":5,"name":"openai","isSubProcessor":false},{"id":6,"name":"Anthropic","isSubProcessor":true}],"pagination":{"cursor":null}}`}
	srv := httptest.NewServer(f)
	t.Cleanup(srv.Close)
	t.Setenv("DRATA_API_KEY", fakeDrataToken)
	t.Setenv("DRATA_API_URL", srv.URL)
	t.Setenv("DRATA_CONNECTION_ID", "")
	old := drataBackoff
	drataBackoff = time.Millisecond
	t.Cleanup(func() { drataBackoff = old })
	return f, out
}

// pushCapture runs push drata with its stderr captured too.
func pushCapture(args ...string) (stdout, stderr string, err error) {
	var o, e bytes.Buffer
	err = runPush(append([]string{"drata"}, args...), &o, &e)
	return o.String(), e.String(), err
}

func TestDrataPushSuccess(t *testing.T) {
	f, out := pushFixture(t, nil)
	stdout, stderr, err := pushCapture("--out", out, "--connection-id", "42", "--drata-vendors")
	if err != nil {
		t.Fatal(err, stdout, stderr)
	}
	body := f.bodies["POST /custom-connections/42/resources/7/records"]
	var got struct{ Data []map[string]any }
	if err := json.Unmarshal(body, &got); err != nil || len(got.Data) == 0 {
		t.Fatalf("records body %s: %v", body, err)
	}
	ids := map[string]map[string]any{}
	for _, r := range got.Data {
		ids[r["id"].(string)] = r
	}
	oa := ids["github.com/o/r:openai"]
	if oa == nil || oa["vendor"] != "OpenAI" || oa["subprocessor"] != true || !strings.Contains(oa["evidence"].(string), ".py:") || oa["commit"] != "abc123" {
		t.Fatalf("openai record: %v", oa)
	}
	// Names, paths and line numbers only: no matched text from the code.
	if bytes.Contains(body, []byte(`"match"`)) || bytes.Contains(body, []byte("import ")) {
		t.Fatalf("records carry code text: %s", body)
	}
	// openai exists without the flag -> PUT; Anthropic already a subprocessor -> nothing.
	if put := f.bodies["PUT /vendors/5"]; string(put) != `{"isSubProcessor":true}` {
		t.Fatalf("PUT /vendors/5 = %q; requests %v", put, f.reqs)
	}
	if _, ok := f.bodies["PUT /vendors/6"]; ok {
		t.Fatal("re-marked a vendor that already is a subprocessor")
	}
	if !strings.Contains(stdout, "vendor records sent in 1 request(s)") || !strings.Contains(stdout, "vendors:") {
		t.Fatalf("stdout: %s", stdout)
	}
}

// 402 on the vendor step (no TPRM): one line, records still sent, exit 0.
func TestDrataVendors402(t *testing.T) {
	f, out := pushFixture(t, map[string][]int{"GET /vendors": {402}})
	stdout, _, err := pushCapture("--out", out, "--connection-id", "42", "--drata-vendors")
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(stdout, "vendor sync skipped") || !strings.Contains(stdout, "HTTP 402") {
		t.Fatalf("stdout: %s", stdout)
	}
	if _, ok := f.bodies["POST /custom-connections/42/resources/7/records"]; !ok {
		t.Fatal("records not sent")
	}
}

// 402 on the records themselves (plan without Custom Connections) fails.
func TestDrataRecords402(t *testing.T) {
	_, out := pushFixture(t, map[string][]int{"POST /custom-connections/": {402}})
	_, _, err := pushCapture("--out", out, "--connection-id", "42", "--resource-id", "7")
	if err == nil || !strings.Contains(err.Error(), "Advanced or Enterprise") {
		t.Fatalf("err = %v", err)
	}
}

func TestDrata412(t *testing.T) {
	_, out := pushFixture(t, map[string][]int{"POST /custom-connections/": {412}})
	_, _, err := pushCapture("--out", out, "--connection-id", "42", "--resource-id", "7")
	var de *drataError
	if !errors.As(err, &de) || de.status != 412 || !strings.Contains(err.Error(), "terms") {
		t.Fatalf("err = %v", err)
	}
}

func TestDrata429ThenOK(t *testing.T) {
	f, out := pushFixture(t, map[string][]int{"POST /custom-connections/": {429, 0}})
	_, stderr, err := pushCapture("--out", out, "--connection-id", "42", "--resource-id", "7")
	if err != nil {
		t.Fatal(err)
	}
	n := 0
	for _, r := range f.reqs {
		if strings.HasPrefix(r, "POST /custom-connections/") {
			n++
		}
	}
	if n != 2 || !strings.Contains(stderr, "rate limited") {
		t.Fatalf("%d record POSTs, stderr %q", n, stderr)
	}
}

// 401 fails non-zero, and the token appears in no output even though the fake
// echoes the Authorization header in its error body.
func TestDrata401NoTokenInOutput(t *testing.T) {
	for _, code := range []int{401, 500, 429} {
		_, out := pushFixture(t, map[string][]int{"POST /custom-connections/": {code}})
		stdout, stderr, err := pushCapture("--out", out, "--connection-id", "42", "--resource-id", "7", "--drata-vendors")
		if err == nil {
			t.Fatalf("HTTP %d: no error", code)
		}
		all := stdout + stderr + err.Error()
		if strings.Contains(all, fakeDrataToken) {
			t.Fatalf("HTTP %d: token in output: %s", code, all)
		}
		if code == 401 && !strings.Contains(err.Error(), "401") {
			t.Fatalf("401 error: %v", err)
		}
	}
	// A wrong token gets 401 from the fake's auth check.
	_, out := pushFixture(t, nil)
	t.Setenv("DRATA_API_KEY", "wrong-"+fakeDrataToken)
	if _, _, err := pushCapture("--out", out, "--connection-id", "42"); err == nil || strings.Contains(err.Error(), fakeDrataToken) {
		t.Fatalf("err = %v", err)
	}
}

func TestDrataNeedsTokenAndHTTPS(t *testing.T) {
	_, out := pushFixture(t, nil)
	t.Setenv("DRATA_API_KEY", "")
	if _, _, err := pushCapture("--out", out, "--connection-id", "42"); err == nil || !strings.Contains(err.Error(), "DRATA_API_KEY") {
		t.Fatalf("err = %v", err)
	}
	for _, u := range []string{"http://public-api.drata.com/public/v2", "https://u:p" + "@public-api.drata.com" /* userinfo; split so it is not read as an email */, "ftp://x"} {
		if _, err := drataBaseURL(u); err == nil {
			t.Fatalf("%s accepted", u)
		}
	}
	if u, err := drataBaseURL("https://public-api.eu.drata.com/public/v2/"); err != nil || u != "https://public-api.eu.drata.com/public/v2" {
		t.Fatal(u, err)
	}
}

// A redirect is never followed, so the key cannot ride it to another URL.
func TestDrataNoRedirect(t *testing.T) {
	_, out := pushFixture(t, nil)
	var hits atomic.Int64
	target := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer target.Close()
	redir := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, target.URL+r.URL.Path, http.StatusTemporaryRedirect)
	}))
	defer redir.Close()
	t.Setenv("DRATA_API_URL", redir.URL)
	_, _, err := pushCapture("--out", out, "--connection-id", "42", "--resource-id", "7")
	if err == nil || !strings.Contains(err.Error(), "HTTP 307") || hits.Load() != 0 {
		t.Fatalf("err = %v, %d requests reached the redirect target", err, hits.Load())
	}
}

// Every batch body stays under the limit, and no record is lost.
func TestDrataBatches(t *testing.T) {
	var recs []drataRecord
	for i := 0; i < 50; i++ {
		recs = append(recs, drataRecord{ID: strings.Repeat("x", 100+i), Evidence: strings.Repeat("a.py:1, ", 20)})
	}
	const limit = 2000
	n := 0
	for _, b := range drataBatches(recs, limit) {
		j, _ := json.Marshal(map[string]any{"data": b})
		if len(j) > limit {
			t.Fatalf("batch of %d bytes > %d", len(j), limit)
		}
		n += len(b)
	}
	if n != len(recs) {
		t.Fatalf("%d of %d records batched", n, len(recs))
	}
}

// A plain scan makes no network call, even with Drata configured.
func TestPlainScanNoNetwork(t *testing.T) {
	var hits atomic.Int64
	srv := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) { hits.Add(1) }))
	defer srv.Close()
	t.Setenv("DRATA_API_KEY", fakeDrataToken)
	t.Setenv("DRATA_API_URL", srv.URL)
	t.Setenv("DRATA_CONNECTION_ID", "42")
	old := http.DefaultTransport
	http.DefaultTransport = roundTripper(func(*http.Request) (*http.Response, error) {
		hits.Add(1)
		return nil, errors.New("network call during a plain scan")
	})
	defer func() { http.DefaultTransport = old }()
	out := t.TempDir()
	if err := runScanner([]string{filepath.Join("internal", "scanner", "testdata", "python-app"), "--out", out, "--cyclonedx"}, io.Discard); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(filepath.Join(out, "ai-subprocessors.json")); err != nil {
		t.Fatal(err)
	}
	if hits.Load() != 0 {
		t.Fatalf("%d network calls during a plain scan", hits.Load())
	}
}

type roundTripper func(*http.Request) (*http.Response, error)

func (f roundTripper) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }
