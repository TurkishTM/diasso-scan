"""Regenerate internal/scanner/catalog_hosts.json from the models.dev catalog (MIT, github.com/anomalyco/models.dev).
Usage: python3 -I scripts/gen_ai_catalog.py [api.json]   (default: download https://models.dev/api.json)
Keeps only providers with an `api` base URL: host -> {id, name}. Run weekly and open a PR with the diff.
ponytail: exact host only; a provider whose base URL is per-tenant (no `api`) is left to rules.go."""
import json, os, sys, urllib.request
from urllib.parse import urlparse
src = sys.argv[1] if len(sys.argv) > 1 else None
# models.dev answers 403 to urllib's default User-Agent.
req = urllib.request.Request("https://models.dev/api.json", headers={"User-Agent": "diasso-scan-catalog/1 (+https://github.com/diasso-dev/diasso-scan)"})
data = json.load(open(src)) if src else json.load(urllib.request.urlopen(req, timeout=60))
GENERIC = {"github.com", "gitlab.com", "api.github.com", "localhost", "127.0.0.1"}  # hosts that name a platform, not a model vendor
out = {}
for pid, p in sorted(data.items()):
    h = (urlparse(p.get("api") or "").hostname or "").lower()
    if h and h not in GENERIC and "${" not in (p.get("api") or "") and h not in out:
        out[h] = {"id": pid, "name": p.get("name") or pid}
dst = os.path.join(os.path.dirname(os.path.abspath(__file__)), "..", "internal", "scanner", "catalog_hosts.json")
json.dump(out, open(dst, "w"), indent=0, sort_keys=True)
print(len(out), "hosts ->", dst)
