package scanner

import "testing"

func TestProviderCoverage(t *testing.T) {
	for _, tc := range []struct {
		name, id, source, tier string
	}{
		{"Cartesia SDK", "cartesia", "from cartesia import Cartesia\nclient = Cartesia()\naudio = client.tts.bytes(model_id='sonic-2', transcript='hi')", TierCalled},
		{"Cartesia request", "cartesia", "import requests\nrequests.post('https://api.cartesia.ai/tts/bytes')", TierCalled},
		{"Cartesia comment", "cartesia", "# TODO: try Cartesia", ""},
		{"Portkey SDK", "portkey", "from portkey_ai import Portkey\nclient = Portkey(api_key='fake')", TierCalled},
		{"Portkey gateway", "portkey", "from openai import OpenAI\nclient = OpenAI(api_key='fake', base_url='https://api.portkey.ai/v1')\nclient.chat.completions.create(model='gpt-4o', messages=[])", TierCalled},
		{"Runway SDK", "runway", "from runwayml import RunwayML\nclient = RunwayML()\ntask = client.image_to_video.create(model='gen4_turbo', prompt_image='https://example.com/a.png')", TierCalled},
		{"Runway docs", "runway", "url = 'https://docs.dev.runwayml.com'", ""},
		{"Writer SDK", "writer", "from writerai import Writer\nclient = Writer()\nchat = client.chat.chat(model='palmyra-x5', messages=[])", TierCalled},
		{"Unrelated Writer", "writer", "class Writer:\n    pass\nw = Writer()", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			inv, _ := scanTree(t, map[string]string{"app.py": tc.source + "\n"})
			wantTiers(t, inv, map[string]string{tc.id: tc.tier})
		})
	}
}
