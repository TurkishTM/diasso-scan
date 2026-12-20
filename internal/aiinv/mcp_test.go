package aiinv

import (
	"bufio"
	"encoding/json"
	"io"
	"path/filepath"
	"strings"
	"testing"
)

// TestMCPServer starts the MCP server in-process and calls the tools on the
// python-app fixture the way a client does.
func TestMCPServer(t *testing.T) {
	inR, inW := io.Pipe()
	outR, outW := io.Pipe()
	done := make(chan error, 1)
	go func() {
		done <- ServeMCP(inR, outW, []string{filepath.Join("testdata", "python-app")}, "test")
		outW.Close()
	}()
	rd := bufio.NewReader(outR)
	id := 0
	call := func(method string, params any) (result map[string]any) {
		t.Helper()
		id++
		b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": id, "method": method, "params": params})
		if _, err := inW.Write(append(b, '\n')); err != nil {
			t.Fatal(err)
		}
		line, err := rd.ReadBytes('\n')
		if err != nil {
			t.Fatal(err)
		}
		var resp struct {
			ID     int            `json:"id"`
			Result map[string]any `json:"result"`
			Error  any            `json:"error"`
		}
		if err := json.Unmarshal(line, &resp); err != nil || resp.ID != id || resp.Error != nil {
			t.Fatalf("%s: bad response %s", method, line)
		}
		return resp.Result
	}
	text := func(r map[string]any) string {
		return r["content"].([]any)[0].(map[string]any)["text"].(string)
	}

	init := call("initialize", map[string]any{"protocolVersion": "2025-06-18", "capabilities": map[string]any{"roots": map[string]any{}}, "clientInfo": map[string]any{"name": "test", "version": "0"}})
	if init["protocolVersion"] != "2025-06-18" || init["serverInfo"].(map[string]any)["name"] != "diasso-scan" {
		t.Fatalf("initialize: %v", init)
	}
	inW.Write([]byte(`{"jsonrpc":"2.0","method":"notifications/initialized"}` + "\n"))
	// The client declared roots: the server asks for them; go-app becomes allowed too.
	line, _ := rd.ReadBytes('\n')
	var ask struct {
		ID     string `json:"id"`
		Method string `json:"method"`
	}
	if json.Unmarshal(line, &ask) != nil || ask.Method != "roots/list" {
		t.Fatalf("want roots/list, got %s", line)
	}
	goApp, _ := filepath.Abs(filepath.Join("testdata", "go-app"))
	b, _ := json.Marshal(map[string]any{"jsonrpc": "2.0", "id": ask.ID, "result": map[string]any{"roots": []any{map[string]any{"uri": "file://" + filepath.ToSlash(goApp)}}}})
	inW.Write(append(b, '\n'))

	var names []string
	for _, tool := range call("tools/list", map[string]any{})["tools"].([]any) {
		names = append(names, tool.(map[string]any)["name"].(string))
	}
	if strings.Join(names, ",") != "scan_ai_vendors,ai_subprocessor_table,ai_questionnaire_draft" {
		t.Fatalf("tools: %v", names)
	}

	r := call("tools/call", map[string]any{"name": "scan_ai_vendors", "arguments": map[string]any{}})
	var inv Inventory
	if r["isError"] == true || json.Unmarshal([]byte(text(r)), &inv) != nil {
		t.Fatalf("scan_ai_vendors: %v", r)
	}
	subs := map[string]bool{}
	for _, p := range inv.Providers {
		subs[p.Name] = p.Subprocessor
	}
	if !subs["OpenAI"] || !subs["Anthropic"] || subs["LangSmith"] || inv.Repo != "python-app" {
		t.Fatalf("scan_ai_vendors providers: %v", subs)
	}
	found := false
	for _, f := range inv.Findings {
		found = found || f.File == "app/claude.py" && f.Line > 0
	}
	if !found {
		t.Fatal("scan_ai_vendors: no file:line evidence for app/claude.py")
	}

	page := text(call("tools/call", map[string]any{"name": "ai_subprocessor_table", "arguments": map[string]any{"path": "."}}))
	for _, want := range []string{"| Provider |", "| OpenAI |", "LangSmith (", "`app/claude.py:"} {
		if !strings.Contains(page, want) {
			t.Fatalf("ai_subprocessor_table: missing %q in\n%s", want, page)
		}
	}

	if r := call("tools/call", map[string]any{"name": "ai_questionnaire_draft", "arguments": map[string]any{"path": goApp}}); r["isError"] == true {
		t.Fatalf("client root go-app: %v", text(r))
	}

	// Outside the allowed directory: refused, as a tool error.
	r = call("tools/call", map[string]any{"name": "ai_subprocessor_table", "arguments": map[string]any{"path": ".."}})
	if r["isError"] != true || !strings.Contains(text(r), "outside the allowed directories") {
		t.Fatalf("path outside: %v", r)
	}

	inW.Close()
	if err := <-done; err != nil {
		t.Fatal(err)
	}
}
