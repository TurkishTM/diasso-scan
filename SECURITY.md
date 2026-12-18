# Security

ai-inventory reads files in the folder you point it at. It makes no network calls, runs no code from the scanned repo, and does not follow symlinks out of the repo. Reports hold matched tokens (module, env var name, host, model id) and `file:line`, never source lines or secret values.

To report a vulnerability, email security@diasso.dev or use "Report a vulnerability" on the [Security tab](https://github.com/diasso-dev/ai-inventory/security) (GitHub private vulnerability reporting). Please include the output of `ai-inventory --version`, a minimal repro and the output you saw. We reply within 3 business days and credit reporters in the release notes unless you ask us not to.

Supported versions: the latest release.
