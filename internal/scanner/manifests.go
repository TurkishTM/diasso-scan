package scanner

import (
	"encoding/xml"
	"regexp"
	"strings"
)

// Manifest readers preserve source lines and report only direct dependencies.
var nugetProviders = map[string]string{
	"openai": "openai", "azure.ai.openai": "azure-openai", "anthropic": "anthropic",
	"anthropic.sdk": "anthropic", "ollamasharp": "ollama", "qdrant.client": "qdrant",
	"microsoft.extensions.ai.openai": "openai", "microsoft.extensions.ai.ollama": "ollama",
}

func nugetNames(raw []string) []string {
	names := make([]string, len(raw))
	d := xml.NewDecoder(strings.NewReader(strings.Join(raw, "\n")))
	for {
		line, _ := d.InputPos()
		tok, err := d.Token()
		if err != nil {
			return names
		}
		elem, ok := tok.(xml.StartElement)
		if !ok || elem.Name.Local != "PackageReference" {
			continue
		}
		for _, attr := range elem.Attr {
			if attr.Name.Local == "Include" {
				names[line-1] = strings.ToLower(attr.Value)
			}
		}
	}
}

var mixProviders = map[string]string{
	"openai_ex": "openai", "openai": "openai", "ex_openai": "openai", "anthropix": "anthropic",
	"anthropic": "anthropic", "ollama": "ollama", "langchain": "langchain",
}
var mixTuple = regexp.MustCompile(`^\s*\{\s*:(\w+)\s*,`)
var mixOnly = regexp.MustCompile(`\bonly:\s*(\[[^]]*\]|:\w+)`)
var mixProd = regexp.MustCompile(`:prod\b`)

func mixNames(raw []string) []string {
	names := make([]string, len(raw))
	for i := 0; i < len(raw); i++ {
		line, _, _ := strings.Cut(raw[i], "#")
		m := mixTuple.FindStringSubmatch(line)
		if m == nil || mixProviders[m[1]] == "" {
			continue
		}
		start := i
		var entry strings.Builder
		for {
			part, _, closed := strings.Cut(line, "}")
			entry.WriteString(part)
			if closed || i+1 == len(raw) {
				break
			}
			i++
			line, _, _ = strings.Cut(raw[i], "#")
			entry.WriteByte(' ')
		}
		if only := mixOnly.FindStringSubmatch(entry.String()); only != nil && !mixProd.MatchString(only[1]) {
			continue
		}
		names[start] = m[1]
	}
	return names
}

var swiftProviders = map[string]string{
	"github.com/macpaw/openai": "openai", "github.com/jamesrochabrun/swiftopenai": "openai",
	"github.com/jamesrochabrun/swiftanthropic": "anthropic", "github.com/kevinhermawan/ollamakit": "ollama",
}
var swiftPackage = regexp.MustCompile(`^\s*\.package\s*\(\s*url:\s*"https?://(github\.com/[^"/]+/[^"/]+)"`)

func swiftNames(raw []string) []string {
	names := make([]string, len(raw))
	for i, line := range stripBlockComments(raw) {
		if m := swiftPackage.FindStringSubmatch(strings.ToLower(line)); m != nil {
			names[i] = strings.TrimSuffix(m[1], ".git")
		}
	}
	return names
}

var dartProviders = map[string]string{
	"dart_openai": "openai", "openai_dart": "openai", "anthropic_sdk_dart": "anthropic",
	"google_generative_ai": "google-gemini", "mistralai_dart": "mistral", "ollama_dart": "ollama",
}

func pubspecNames(raw []string) []string {
	names := make([]string, len(raw))
	indent := -1
	for i, line := range raw {
		line, _, _ = strings.Cut(line, "#")
		line = strings.TrimRight(line, " \t\r")
		if line == "" {
			continue
		}
		key := strings.TrimLeft(line, " ")
		depth := len(line) - len(key)
		if depth == 0 {
			indent = -1
			if key == "dependencies:" {
				indent = 0
			}
			continue
		}
		if indent == 0 {
			indent = depth
		}
		if depth == indent {
			if name, _, ok := strings.Cut(key, ":"); ok {
				names[i] = strings.Trim(strings.TrimSpace(name), "'\x22")
			}
		}
	}
	return names
}
