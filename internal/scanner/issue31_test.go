package scanner

import "testing"

// #31: MaxKB's Django data migration INSERTs function templates whose code is
// text in a string; each template names one vendor URL. Nothing in the app
// builds a client, so Bocha and Google Programmable Search are mentions.
func TestIssue31MigrationStrings(t *testing.T) {
	inv, _ := scanTree(t, map[string]string{"apps/function_lib/migrations/0003_functionlib_icon.py": "" +
		"from django.db import migrations, models\n\n" +
		"function_template = '''\n" +
		"INSERT INTO function_lib (id, name, code) VALUES ('c75c', 'bocha', '\n" +
		"    import requests\n" +
		"    url = \"https://api.bochaai.com/v1/web-search\"\n" +
		"    response = requests.request(\"POST\", url, headers=headers, data=payload)\n" +
		"');\n" +
		"INSERT INTO function_lib (id, name, code) VALUES ('e89a', 'google', '\n" +
		"    url = \"https://customsearch.googleapis.com/customsearch/v1\"\n" +
		"    response = requests.get(url, params=params)\n" +
		"');\n" +
		"'''\n\n" +
		"class Migration(migrations.Migration):\n" +
		"    operations = [migrations.RunSQL(function_template)]\n"})
	notCalled(t, inv, "bocha", "google-pse")
	if tierOf(inv, "bocha") != TierMentioned {
		t.Errorf("bocha tier = %q, want %q", tierOf(inv, "bocha"), TierMentioned)
	}

	// The same request in the app's own code is still a call.
	inv, _ = scanTree(t, map[string]string{"apps/function_lib/bocha.py": "" +
		"import requests\n" +
		"def search(query, apikey):\n" +
		"    url = \"https://api.bochaai.com/v1/web-search\"\n" +
		"    return requests.request(\"POST\", url, headers={\"Authorization\": \"Bearer \" + apikey})\n"})
	wantTiers(t, inv, map[string]string{"bocha": TierCalled})
}
