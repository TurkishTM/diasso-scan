package main

// `diasso-scan push drata`: the one network call Diasso Scan can make, and only
// when the user runs it. It reads the JSON report an earlier scan wrote (no
// rescan) and upserts one record per AI vendor into a Drata Custom Connection,
// and with --drata-vendors marks the AI subprocessors in Drata Vendors.
// API: https://developers.drata.com/openapi/reference/v2/tag/Custom-Connections/

import (
	"bytes"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/diasso-dev/diasso-scan/internal/scanner"
)

const (
	drataDefaultURL = "https://public-api.drata.com/public/v2" // EU: public-api.eu.drata.com, APAC: public-api.apac.drata.com
	drataMaxJSON    = 5_000_000                                // Drata's documented request limit (5 MB of JSON)
	drataBatchBytes = 4 << 20                                  // ponytail: 4 MiB batches leave room under the 5 MB limit
	drataMaxRefs    = 200                                      // file:line locations per record; the rest is counted
)

// Test hooks: retries and the first backoff step for HTTP 429.
var (
	drataRetries = 5
	drataBackoff = time.Second
)

// drataRecord is one Custom Connection record: one AI vendor in one repo. It
// carries names, paths and line numbers only, never source code.
type drataRecord struct {
	ID            string `json:"id"` // upsert key: repo + vendor, so many repos can share one connection
	Vendor        string `json:"vendor"`
	VendorID      string `json:"vendorId"`
	Kind          string `json:"kind"`
	Subprocessor  bool   `json:"subprocessor"`
	Tier          string `json:"tier"`
	Models        string `json:"models"`
	Evidence      string `json:"evidence"` // "path:line, path:line"
	EvidenceCount int    `json:"evidenceCount"`
	Repo          string `json:"repo"`
	Commit        string `json:"commit"`
	Scanner       string `json:"scanner"`
	PushedAt      string `json:"pushedAt"`
}

func runPush(args []string, stdout, stderr io.Writer) error {
	const usage = "Usage: diasso-scan push drata [--out DIR] --connection-id ID [--resource-id ID] [--drata-vendors]\n\n" +
		"Sends the report from an earlier scan (DIR/ai-subprocessors.json) to a Drata Custom Connection:\n" +
		"one record per AI vendor with file:line evidence. Needs DRATA_API_KEY in the environment\n" +
		"(never a flag); DRATA_API_URL picks the region (default " + drataDefaultURL + ").\n\nFlags:\n"
	if len(args) == 0 || args[0] != "drata" {
		fmt.Fprint(stderr, usage)
		if len(args) > 0 && (args[0] == "-h" || args[0] == "-help" || args[0] == "--help") {
			return nil
		}
		return errors.New("push: the only target is drata (diasso-scan push drata)")
	}
	fset := flag.NewFlagSet("push drata", flag.ContinueOnError)
	fset.SetOutput(stderr)
	out := fset.String("out", "diasso-scan", "directory with ai-subprocessors.json from an earlier scan")
	conn := fset.String("connection-id", os.Getenv("DRATA_CONNECTION_ID"), "Drata Custom Connection id, or name:<clientAlias> (default $DRATA_CONNECTION_ID)")
	res := fset.String("resource-id", "", "Custom Resource id (default: the connection's only resource)")
	vendors := fset.Bool("drata-vendors", false, "also add each AI subprocessor to Drata Vendors with isSubProcessor=true (needs Drata TPRM; skipped with a note on HTTP 402)")
	fset.Usage = func() { fmt.Fprint(stderr, usage); fset.PrintDefaults() }
	if err := fset.Parse(args[1:]); err != nil {
		return err
	}
	if fset.NArg() > 0 {
		return fmt.Errorf("push drata: unexpected argument %q", fset.Arg(0))
	}
	token := strings.TrimSpace(os.Getenv("DRATA_API_KEY"))
	if token == "" {
		return errors.New("push drata: set DRATA_API_KEY (the token is read from the environment only)")
	}
	base, err := drataBaseURL(os.Getenv("DRATA_API_URL"))
	if err != nil {
		return err
	}
	if *conn == "" {
		return errors.New("push drata: --connection-id (or DRATA_CONNECTION_ID) is required; see docs/drata.md to create the connection")
	}
	// Same fallback as the scan: ./diasso-scan may be the binary itself.
	outSet := false
	fset.Visit(func(f *flag.Flag) { outSet = outSet || f.Name == "out" })
	if fi, err := os.Stat(*out); !outSet && err == nil && !fi.IsDir() {
		*out = "diasso-scan-report"
	}
	inv, err := scanner.ReadJSON(filepath.Join(*out, "ai-subprocessors.json"))
	if err != nil {
		return fmt.Errorf("push drata: %w (run the scan first, or point --out at its reports)", err)
	}
	// No redirects: Go keeps the Authorization header on a same-host redirect even
	// from https to http, so a 3xx fails as an HTTP error instead.
	c := &drataClient{base: base, token: token, log: stderr, http: &http.Client{Timeout: time.Minute,
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }}}
	if *res == "" {
		if *res, err = c.resource(*conn); err != nil {
			return err
		}
	}
	recs := drataRecords(inv, time.Now())
	if len(recs) == 0 {
		fmt.Fprintln(stdout, "drata: the report lists no AI vendors; nothing sent")
	} else {
		path := "/custom-connections/" + url.PathEscape(*conn) + "/resources/" + url.PathEscape(*res) + "/records"
		batches := drataBatches(recs, drataBatchBytes)
		for _, b := range batches {
			if err := c.do(http.MethodPost, path, map[string]any{"data": b}, nil); err != nil {
				return err
			}
		}
		fmt.Fprintf(stdout, "drata: %d vendor records sent in %d request(s) to custom connection %s, resource %s\n", len(recs), len(batches), *conn, *res)
	}
	if *vendors {
		return c.syncVendors(inv, stdout)
	}
	return nil
}

// drataBaseURL validates DRATA_API_URL: https only (plain http to a loopback
// host for local fakes), no credentials in the URL.
func drataBaseURL(raw string) (string, error) {
	if raw == "" {
		return drataDefaultURL, nil
	}
	u, err := url.Parse(raw)
	if err != nil || u.Host == "" || u.User != nil {
		return "", errors.New("push drata: DRATA_API_URL must be a URL like " + drataDefaultURL)
	}
	if ip := net.ParseIP(u.Hostname()); u.Scheme != "https" && !(u.Scheme == "http" && (u.Hostname() == "localhost" || ip != nil && ip.IsLoopback())) {
		return "", errors.New("push drata: DRATA_API_URL must use https (the API key is sent with every request)")
	}
	return strings.TrimRight(u.String(), "/"), nil
}

// drataRecords turns the report into one record per AI vendor.
func drataRecords(inv *scanner.Inventory, now time.Time) []drataRecord {
	refs, seen := map[string][]string{}, map[string]bool{}
	for _, f := range inv.Findings {
		ref := f.File + ":" + strconv.Itoa(f.Line)
		if f.Provider == "" || seen[f.Provider+"\x00"+ref] {
			continue
		}
		seen[f.Provider+"\x00"+ref] = true
		refs[f.Provider] = append(refs[f.Provider], ref)
	}
	var recs []drataRecord
	for _, p := range inv.Providers {
		ev, more := refs[p.ID], ""
		if len(ev) > drataMaxRefs {
			ev, more = ev[:drataMaxRefs], fmt.Sprintf(" (+%d more in ai-subprocessors.json)", len(ev)-drataMaxRefs)
		}
		recs = append(recs, drataRecord{
			ID: inv.Repo + ":" + p.ID, Vendor: p.Name, VendorID: p.ID, Kind: p.Kind, Subprocessor: p.Subprocessor, Tier: p.Tier,
			Models: strings.Join(p.Models, ", "), Evidence: strings.Join(ev, ", ") + more, EvidenceCount: p.Evidence,
			Repo: inv.Repo, Commit: inv.Commit, Scanner: strings.TrimSpace("diasso-scan " + inv.ToolVersion), PushedAt: now.UTC().Format(time.RFC3339),
		})
	}
	return recs
}

// drataBatches splits records so each {"data":[...]} body stays under limit bytes.
func drataBatches(recs []drataRecord, limit int) [][]drataRecord {
	const wrap = len(`{"data":[]}`)
	var out [][]drataRecord
	var cur []drataRecord
	size := wrap
	for _, r := range recs {
		b, _ := json.Marshal(r)
		if len(cur) > 0 && size+len(b)+1 > limit {
			out, cur, size = append(out, cur), nil, wrap
		}
		cur, size = append(cur, r), size+len(b)+1
	}
	if len(cur) > 0 {
		out = append(out, cur)
	}
	return out
}

type drataClient struct {
	base, token string
	log         io.Writer
	http        *http.Client
}

// drataError is a non-2xx answer. Its text never holds the token.
type drataError struct {
	status       int
	method, path string
	body         string
}

func (e *drataError) Error() string {
	switch e.status {
	case http.StatusUnauthorized:
		return "drata: the API key was rejected (HTTP 401): check DRATA_API_KEY, and DRATA_API_URL for EU or APAC accounts"
	case http.StatusForbidden:
		return fmt.Sprintf("drata: the API key lacks a permission for %s %s (HTTP 403); see docs/drata.md for the scopes", e.method, e.path)
	case http.StatusPaymentRequired:
		return "drata: this Drata plan lacks the feature (HTTP 402): custom connections need the Advanced or Enterprise plan"
	case http.StatusPreconditionFailed:
		return "drata: accept Drata's API terms and conditions in the Drata app, then rerun (HTTP 412)"
	case http.StatusTooManyRequests:
		return fmt.Sprintf("drata: still rate limited after %d retries (HTTP 429)", drataRetries)
	}
	return fmt.Sprintf("drata: %s %s: HTTP %d: %s", e.method, e.path, e.status, e.body)
}

// do sends one JSON request, retrying HTTP 429 with backoff (Retry-After
// first), and decodes a 2xx answer into out when out is not nil.
func (c *drataClient) do(method, path string, body, out any) error {
	var b []byte
	if body != nil {
		var err error
		if b, err = json.Marshal(body); err != nil {
			return err
		}
		if len(b) > drataMaxJSON {
			return fmt.Errorf("drata: request of %d bytes is over Drata's 5 MB limit", len(b))
		}
	}
	for attempt := 0; ; attempt++ {
		req, err := http.NewRequest(method, c.base+path, bytes.NewReader(b))
		if err != nil {
			return errors.New(c.redact(err.Error()))
		}
		req.Header.Set("Authorization", "Bearer "+c.token)
		req.Header.Set("Accept", "application/json")
		req.Header.Set("User-Agent", "diasso-scan/"+buildVersion())
		if body != nil {
			req.Header.Set("Content-Type", "application/json")
		}
		resp, err := c.http.Do(req)
		if err != nil {
			return errors.New(c.redact(err.Error()))
		}
		data, _ := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
		resp.Body.Close()
		if resp.StatusCode == http.StatusTooManyRequests && attempt < drataRetries {
			wait := drataBackoff << attempt
			if s, err := strconv.Atoi(strings.TrimSpace(resp.Header.Get("Retry-After"))); err == nil && s >= 0 {
				wait = min(time.Duration(s)*time.Second, time.Minute)
			}
			fmt.Fprintf(c.log, "drata: rate limited (HTTP 429), retrying in %s\n", wait)
			time.Sleep(wait)
			continue
		}
		if resp.StatusCode/100 != 2 {
			return &drataError{status: resp.StatusCode, method: method, path: path, body: c.redact(strings.TrimSpace(string(data[:min(len(data), 300)])))}
		}
		if out != nil && len(data) > 0 {
			if err := json.Unmarshal(data, out); err != nil {
				return fmt.Errorf("drata: %s %s: unreadable answer: %v", method, path, err)
			}
		}
		return nil
	}
}

func (c *drataClient) redact(s string) string {
	if c.token == "" {
		return s
	}
	return strings.ReplaceAll(s, c.token, "[DRATA_API_KEY]")
}

// resource finds the connection's only live Custom Resource.
func (c *drataClient) resource(conn string) (string, error) {
	var got struct {
		CustomResources []struct {
			ID        json.Number `json:"id"`
			DeletedAt *string     `json:"deletedAt"`
		} `json:"customResources"`
	}
	if err := c.do(http.MethodGet, "/custom-connections/"+url.PathEscape(conn)+"?expand[]=customResources", nil, &got); err != nil {
		return "", fmt.Errorf("%w (or pass --resource-id)", err)
	}
	var ids []string
	for _, r := range got.CustomResources {
		if r.DeletedAt == nil {
			ids = append(ids, r.ID.String())
		}
	}
	if len(ids) != 1 {
		return "", fmt.Errorf("drata: connection %s has %d custom resources; pass --resource-id", conn, len(ids))
	}
	return ids[0], nil
}

// syncVendors makes every AI subprocessor a Drata Vendor with isSubProcessor
// set. HTTP 402 (no TPRM on the plan) skips the step with one line.
func (c *drataClient) syncVendors(inv *scanner.Inventory, stdout io.Writer) error {
	err := c.vendors(inv, stdout)
	var de *drataError
	if errors.As(err, &de) && de.status == http.StatusPaymentRequired {
		fmt.Fprintln(stdout, "drata: vendor sync skipped: this Drata account has no TPRM feature (HTTP 402); the records were sent")
		return nil
	}
	return err
}

func (c *drataClient) vendors(inv *scanner.Inventory, stdout io.Writer) error {
	type vendor struct {
		ID             json.Number `json:"id"`
		Name           string      `json:"name"`
		IsSubProcessor bool        `json:"isSubProcessor"`
	}
	// ponytail: list every vendor and match names case-insensitively; GET /vendors
	// has no name filter. An archived vendor that the list leaves out gets a new twin.
	have := map[string]vendor{}
	for cursor, pages := "", 0; pages < 1000; pages++ {
		q := "/vendors?size=500"
		if cursor != "" {
			q += "&cursor=" + url.QueryEscape(cursor)
		}
		var page struct {
			Data       []vendor `json:"data"`
			Pagination struct {
				Cursor *string `json:"cursor"`
			} `json:"pagination"`
		}
		if err := c.do(http.MethodGet, q, nil, &page); err != nil {
			return err
		}
		for _, v := range page.Data {
			have[strings.ToLower(strings.TrimSpace(v.Name))] = v
		}
		if page.Pagination.Cursor == nil || *page.Pagination.Cursor == "" || *page.Pagination.Cursor == cursor {
			break
		}
		cursor = *page.Pagination.Cursor
	}
	created, marked, kept := 0, 0, 0
	for _, p := range inv.Providers {
		if !p.Subprocessor {
			continue
		}
		v, ok := have[strings.ToLower(p.Name)]
		var err error
		switch {
		case ok && v.IsSubProcessor:
			kept++
		case ok:
			err = c.do(http.MethodPut, "/vendors/"+url.PathEscape(v.ID.String()), map[string]any{"isSubProcessor": true}, nil)
			marked++
		default:
			err = c.do(http.MethodPost, "/vendors", map[string]any{"name": p.Name, "isSubProcessor": true}, nil)
			created++
		}
		if err != nil {
			return err
		}
	}
	fmt.Fprintf(stdout, "drata: vendors: %d added, %d marked as subprocessor, %d already listed as one\n", created, marked, kept)
	return nil
}
