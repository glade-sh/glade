# Assurance Case

This document argues that Glade meets its security requirements. It covers
the threat model, the trust boundaries, how secure design principles are
applied, and how common implementation weaknesses are countered. The facts it
relies on are in [SECURITY.md](../SECURITY.md) and
[Security & Trust](SECURITY_TRUST.md).

## Security requirements

Glade is a local binary. Users can expect that:

1. Glade does not send project source to any Glade-hosted service.
2. Local servers (playground, LWC and Visualforce preview, DAP, LSP, local
   API) accept requests only from the local machine by default, and reject
   cross-site browser requests.
3. Running a project's Apex code locally cannot make real network callouts.
   Callouts run against local mocks or return a diagnostic.
4. Release archives can be verified: checksums, signed provenance, and SBOMs
   tie each archive to the tagged source and the release workflow.
5. Plugin archives are checked against their checksums before install.
6. Glade writes only inside the project, the `.glade` directory, the database
   path given with `--db`, and its own user data directory.

Users should not expect that:

- Glade sandboxes the Apex code it runs. Local Apex runs with the user's
  permissions on that machine, like any test runner. Run only projects you
  trust.
- Installed plugins are sandboxed. A plugin is a separate executable with the
  user's permissions. Install only plugins you trust.
- The Apex `Crypto` class is safe for new designs. It exposes MD5 and SHA-1
  because Salesforce does. Glade's own security mechanisms do not use them.

## Threat model

| Actor | Goal | Example |
|---|---|---|
| Malicious website | Reach a local Glade server from the user's browser | DNS rebinding or cross-site requests to the local API |
| Network attacker | Tamper with a download or update | Swapping a release archive in transit |
| Compromised mirror or account | Publish a modified release | Uploading a modified archive to the download host |
| Crafted project or archive | Make Glade write outside its directories or crash | Path traversal in a plugin archive or static resource |
| Malicious dependency | Ship a vulnerable or malicious module | A Go or npm dependency with a known CVE |

Out of scope: an attacker who already runs code as the user, and a project or
plugin the user chose to run (see above).

## Trust boundaries

1. **Browser ↔ local servers.** Requests cross from any web page the user
   visits to Glade's loopback listeners.
2. **Project files ↔ Glade.** Apex, LWC, metadata, and static resources are
   untrusted input to the parser, checker, and runtime.
3. **Network ↔ installer and updater.** Release files arrive from
   `downloads.glade.sh` and GitHub.
4. **Glade ↔ plugins.** Plugin archives are downloaded and installed, then run
   as separate processes.
5. **Glade ↔ Salesforce CLI.** Optional commands call `sf` against an org the
   user selects.
6. **Source repository ↔ release pipeline.** Only tagged commits that pass the
   release gates become published releases.

## Secure design principles

- **Least privilege.** Servers bind to `127.0.0.1` by default. Public
  listeners need an explicit flag and an allowlist of host names
  (`GLADE_SERVER_ALLOWED_HOSTS`). Glade needs no Salesforce login for local
  checks.
- **Fail-safe defaults.** Requests with a wrong `Host`, a cross-site
  `Sec-Fetch-Site`, or a foreign `Origin` are rejected before routing
  (`internal/server/request_authority.go`, `request_origin.go`). Apex
  callouts fail closed to a diagnostic when no mock exists. The release
  verifier stops at the first failed check.
- **Complete mediation.** Every local HTTP server is wrapped in the same
  authority guard, so no route skips the check. The one exception is the
  public playground mode for hosted demos, which applies its own same-origin,
  proxy, and rate-limit checks.
- **Economy of mechanism.** One Go binary, Go standard library crypto and TLS,
  and no hosted service.
- **Open design.** The source, release workflow, and verification script are
  public. Security does not depend on secrecy.
- **Separation of privilege.** Publishing a release needs a signed tag, an
  exact-SHA successful required CI run, and a separate Salesforce correctness
  check. See [RELEASE_POLICY.md](RELEASE_POLICY.md).
- **Psychological acceptability.** `glade update` verifies downloads for the
  user. The standalone verifier is one script.

## Countering common weaknesses

| Weakness (CWE) | How Glade counters it |
|---|---|
| Memory safety (CWE-119, -787, -416) | Glade is written in Go, which is memory-safe. The only C code is the generated tree-sitter Apex parser and a small macOS FSEvents binding, kept behind narrow interfaces. The Go race detector runs in CI. |
| Injection into SQL (CWE-89) | SQLite access passes values as query parameters. The only formatted statement sets the schema version from an integer. |
| OS command injection (CWE-78) | External tools (`sf`, `node`, `git`) are started with `exec.Command` and an argument list, not through a shell. The one shell call is `glade update`, which runs the installer script embedded in the binary, and only after the user opts in. |
| Path traversal (CWE-22) | Paths from plugin archives, playground files, and run output are cleaned and rejected if they leave their root (`filepath.IsLocal` or an explicit `..` check). |
| Cross-site request forgery and DNS rebinding (CWE-352, -350) | The host and origin guard on every local server (above). |
| Resource exhaustion (CWE-400) | Local HTTP servers set read and header timeouts. Apex execution enforces Salesforce governor limits. |
| Missing integrity check on download (CWE-494) | SHA-256 checksums over HTTPS, Sigstore provenance, and CycloneDX attestations, verified by the installer and the verifier script. Plugin archives are checked against `checksums.txt`. |
| Improper certificate validation (CWE-295) | Go's TLS defaults are used. No code disables certificate verification. |
| Use of weak crypto (CWE-327) | Glade's own checks use SHA-256 and Sigstore (ECDSA P-256). MD5 and SHA-1 appear only in the Apex `Crypto` emulation. |
| Hard-coded or leaked credentials (CWE-798) | A leak scan and a repository guard run in CI and block secrets and private identifiers. |
| Known-vulnerable dependencies (CWE-1395) | `govulncheck`, `npm audit`, and GitHub Dependency Review run in CI. Each release ships SBOMs. |

## Evidence

- Static analysis: CodeQL (security-extended), gosec, and govulncheck. See
  [CODEQL.md](CODEQL.md).
- Dynamic analysis: Go fuzz tests, the race detector, and the full test suite
  on every pull request.
- Memory safety of the vendored C parser: a weekly
  [parser fuzz workflow](../.github/workflows/parser-fuzz.yml) runs
  `FuzzParseSource` under AddressSanitizer.
- Release integrity: [Verify a release archive](../SECURITY.md#verify-a-release-archive).
- Repository posture: [OpenSSF Scorecard](https://scorecard.dev/viewer/?uri=github.com/glade-sh/glade)
  and the [OpenSSF Best Practices badge](https://www.bestpractices.dev/projects/17306).

## Known limits

- gosec runs with `-no-fail` while its baseline is triaged. New high findings
  block releases unless documented as false positives.
