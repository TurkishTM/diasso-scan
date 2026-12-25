package scanner

import "testing"

// Scanner gap 12-24 (Dub): packages/ui/src/icons/openai.tsx declares an SVG
// icon component `export function OpenAI(props)`. A declaration is not a
// constructor call, so it gives no called row; `new OpenAI()` still does.
func TestGapIconComponentNotCall(t *testing.T) {
	icon := "import { SVGProps } from \"react\";\n\nexport function OpenAI({ className, ...props }: SVGProps<SVGSVGElement>) {\n  return <svg className={className} />;\n}\n"
	inv, _ := scanTree(t, map[string]string{"packages/ui/src/icons/openai.tsx": icon})
	if got := tierOf(inv, "openai"); got == TierCalled {
		t.Errorf("icon component: openai tier = %q, want no called row", got)
	}
	inv, _ = scanTree(t, map[string]string{"lib/ai.ts": "import OpenAI from \"openai\";\nconst client = new OpenAI();\n"})
	wantTiers(t, inv, map[string]string{"openai": TierCalled})
}
