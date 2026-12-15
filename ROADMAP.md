# Roadmap

This roadmap covers December 2026 through December 2027. It says what Glade
plans to do and what it will not do. Dates are targets, not promises. The
roadmap is reviewed at each minor release.

## Goals

Glade runs Salesforce Apex, LWC, and project tests on a laptop, with behavior
that matches Salesforce. Every item below serves one of two priorities, in
this order:

1. **Salesforce alignment.** Local results match native Salesforce results.
2. **Speed.** Local runs are fast enough to use on every save.

Speed never wins over alignment.

## Planned

### v0.4.0 (December 2026)

- Wider Apex runtime and standard library conformance, checked against
  captured native Salesforce behavior.
- Performance work on parsing, checking, and test startup, measured against
  the previous release.
- The public launch of glade.sh.

### 2027

- Close the scoped items in [Known gaps](docs/KNOWN_GAPS.md), starting with
  the ones users report most.
- Keep pace with new Salesforce API versions after each Salesforce release.
- Broader LWC local preview and test coverage. See [LWC support](docs/LWC_SUPPORT.md).
- Editor support: LSP and debugger improvements. See [EDITOR.md](docs/EDITOR.md).
- Supply chain: keep signed provenance and SBOMs on every release, and work
  toward the OpenSSF Best Practices silver level.
- Plugin ecosystem: a stable plugin protocol and more first-party plugins in
  [Glade Tools](https://github.com/glade-sh/glade-tools).

## Not planned

- **A hosted Glade service.** Glade will not send project source to a Glade
  server. It stays a local binary.
- **Replacing Salesforce.** Glade does not deploy to orgs or replace
  Salesforce test runs required for deployment. It gives fast local feedback
  before them.
- **Copying Salesforce code.** Behavior comes from public documentation and
  authorized black-box comparison. See [CLEAN_ROOM.md](docs/CLEAN_ROOM.md).
- **Hosted platform services.** Slack and hosted ConnectApi services are
  outside the local runtime scope. The release policy describes the local
  DataWeave and Account record-feed pilots.
  [Release policy](docs/RELEASE_POLICY.md#salesforce-api-versions)

## Suggesting changes

Open an issue describing the workflow you need. Roadmap changes are pull
requests to this file.
