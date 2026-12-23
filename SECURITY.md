# Security

Diasso Scan just reads files in the folder you point it at. A scan doesn't call the network or run code from the repo, and it won't follow symlinks out of the repo. Reports hold matched tokens (module, env var name, host, model id) and `file:line`, not source lines or secret values. Drata push is the one exception. It's opt-in: the network is used only when you run `diasso-scan push drata`, and only to the Drata URL you set.

To report a vulnerability, email security@diasso.dev or use "Report a vulnerability" on the [Security tab](https://github.com/diasso-dev/diasso-scan/security) (GitHub private vulnerability reporting). Please include the output of `diasso-scan --version`, a minimal repro and the output you saw. We reply within 3 business days and credit reporters in the release notes unless you ask us not to.

Supported versions: the latest release.
