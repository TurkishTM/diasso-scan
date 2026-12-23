package scanner

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// TestCycloneDXSchema validates the AI-BOM of every fixture and example
// report against the official CycloneDX 1.6 schema (testdata/cyclonedx), and
// pins the mapping: vendors as services, models, AI packages with purls.
func TestCycloneDXSchema(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("testdata", "cyclonedx", "bom-1.6.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	var schema map[string]any
	if err := json.Unmarshal(raw, &schema); err != nil {
		t.Fatal(err)
	}
	bogus := map[string]any{"bomFormat": "CycloneDX", "specVersion": "1.6", "components": []any{map[string]any{"type": "model", "name": "x"}}, "x": 1}
	if errs := validate(schema, schema, bogus, "$"); len(errs) < 2 {
		t.Fatalf("validator lets a bad component type and an unknown field through: %v", errs)
	}
	reports, _ := filepath.Glob(filepath.Join("testdata", "golden", "*", "ai-subprocessors.json"))
	ex, _ := filepath.Glob(filepath.Join("..", "..", "public", "diasso-scan", "examples", "*", "ai-subprocessors.json"))
	if len(ex) == 0 { // the public repo
		ex, _ = filepath.Glob(filepath.Join("..", "..", "examples", "*", "ai-subprocessors.json"))
	}
	for _, p := range append(reports, ex...) {
		inv, err := ReadJSON(p)
		if err != nil {
			t.Fatal(err)
		}
		var a, b bytes.Buffer
		if err := WriteCycloneDX(&a, inv); err != nil {
			t.Fatal(err)
		}
		WriteCycloneDX(&b, inv)
		var bom map[string]any
		if err := json.Unmarshal(a.Bytes(), &bom); err != nil {
			t.Fatal(err)
		}
		for _, e := range validate(schema, schema, bom, "$") {
			t.Errorf("%s: %s", p, e)
		}
		if serial(t, &a) != serial(t, &b) {
			t.Errorf("%s: serialNumber changes between runs", p)
		}
	}

	inv, err := ReadJSON(filepath.Join("testdata", "golden", "ts-app", "ai-subprocessors.json"))
	if err != nil {
		t.Fatal(err)
	}
	bom := cdxBuild(inv)
	types := map[string]string{}
	for _, c := range bom.Components {
		types[c.Ref] = c.Type
	}
	for ref, want := range map[string]string{"pkg:npm/%40ai-sdk/openai": "library", "pkg:npm/openai": "library", "model:openai/gpt-4o": "machine-learning-model"} {
		if types[ref] != want {
			t.Errorf("%s: type %q, want %q (have %v)", ref, types[ref], want, types)
		}
	}
	var svc []string
	for _, s := range bom.Services {
		svc = append(svc, s.Ref)
	}
	if want := []string{"service:google-gemini", "service:openai", "service:openrouter", "service:qdrant"}; !slices.Equal(svc, want) {
		t.Errorf("services %v, want %v (vercel-ai-sdk is a library, not a service)", svc, want)
	}
	var x, y bytes.Buffer
	WriteCycloneDX(&x, inv)
	inv.Providers[0].Tier = TierMentioned // the serial follows the content
	WriteCycloneDX(&y, inv)
	if serial(t, &x) == serial(t, &y) {
		t.Error("serialNumber ignores a tier change")
	}
}

func serial(t *testing.T, b *bytes.Buffer) string {
	var v struct{ SerialNumber string }
	if err := json.Unmarshal(b.Bytes(), &v); err != nil || v.SerialNumber == "" {
		t.Fatalf("no serialNumber: %v", err)
	}
	return v.SerialNumber
}

// validate checks v against schema node s for the keywords the CycloneDX 1.6
// schema uses. ponytail: format, uniqueItems and the external $refs (SPDX ids,
// JSF signatures) are not checked; the AI-BOM writes none of those fields.
// cyclonedx-cli validate is the full check (see CHANGELOG for the last run).
func validate(root, s map[string]any, v any, at string) (errs []string) {
	if r, ok := s["$ref"].(string); ok {
		if name, ok := strings.CutPrefix(r, "#/definitions/"); ok {
			return validate(root, root["definitions"].(map[string]any)[name].(map[string]any), v, at)
		}
		return nil
	}
	bad := func(f string, a ...any) { errs = append(errs, at+": "+fmt.Sprintf(f, a...)) }
	if t, ok := s["type"].(string); ok {
		okType := map[string]bool{
			"object":  is[map[string]any](v),
			"array":   is[[]any](v),
			"string":  is[string](v),
			"boolean": is[bool](v),
			"number":  is[float64](v),
			"integer": is[float64](v) && v.(float64) == float64(int64(v.(float64))),
		}[t]
		if !okType {
			bad("want %s, got %T", t, v)
			return errs
		}
	}
	if e, ok := s["enum"].([]any); ok && !slices.ContainsFunc(e, func(x any) bool { return x == v }) {
		bad("%v not in enum", v)
	}
	if str, ok := v.(string); ok {
		if p, ok := s["pattern"].(string); ok && !regexp.MustCompile(p).MatchString(str) {
			bad("%q does not match %s", str, p)
		}
		if n, ok := s["minLength"].(float64); ok && len(str) < int(n) {
			bad("shorter than %v", n)
		}
	}
	if n, ok := v.(float64); ok {
		if m, ok := s["minimum"].(float64); ok && n < m {
			bad("%v below %v", n, m)
		}
	}
	switch x := v.(type) {
	case map[string]any:
		props, _ := s["properties"].(map[string]any)
		req, _ := s["required"].([]any)
		for _, k := range req {
			if _, ok := x[k.(string)]; !ok {
				bad("missing %s", k)
			}
		}
		for k, val := range x {
			if ps, ok := props[k].(map[string]any); ok {
				errs = append(errs, validate(root, ps, val, at+"."+k)...)
			} else if ap, ok := s["additionalProperties"].(bool); ok && !ap {
				bad("field %s not allowed", k)
			}
		}
	case []any:
		if it, ok := s["items"].(map[string]any); ok {
			for i, e := range x {
				errs = append(errs, validate(root, it, e, fmt.Sprintf("%s[%d]", at, i))...)
			}
		}
	}
	for _, kw := range []string{"oneOf", "anyOf"} {
		if alts, ok := s[kw].([]any); ok {
			n := 0
			for _, a := range alts {
				if len(validate(root, a.(map[string]any), v, at)) == 0 {
					n++
				}
			}
			if n == 0 || kw == "oneOf" && n > 1 {
				bad("%s: %d of %d alternatives match", kw, n, len(alts))
			}
		}
	}
	return errs
}

func is[T any](v any) bool { _, ok := v.(T); return ok }
