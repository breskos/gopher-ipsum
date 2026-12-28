# Security Policy

## Supported versions

Security fixes are made for the latest released version.

## Reporting a vulnerability

Please do **not** open a public issue for security problems. Report them
privately through
[GitHub Security Advisories](https://github.com/breskos/gopher-ipsum/security/advisories/new).
Once a fix is available, the advisory is published together with a new
release.

gopher-ipsum is designed to evaluate untrusted formulas: it has no access to
the file system or network, limits the nesting depth (`ipsum.MaxDepth`) and the
number of sample points (`ipsum.MaxSamplePoints`), and is fuzz-tested. Inputs
that make it panic, hang or use unbounded memory are considered security bugs.
