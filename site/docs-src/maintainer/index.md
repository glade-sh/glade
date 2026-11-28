---
pageType: hub
canonicalTask: /maintainer/
description: Improve a focused local workflow, documentation, or accessibility. Find the right repository and distinguish implementation from compatibility evidence.
---

# Contributors {#maintainer}

Use these contributor guides when changing Glade itself. User setup stays in the guide.
Runtime coverage, release proof, plugin runtime work, and glade-tools work live
here.

Glade stays the product front door. Keep parsing, indexing, semantic checks,
the VM, the test runner, SOQL, DML, storage, schema, server runtime, and product
CLI commands in this repository.

Keep heavy maintenance work in first-party tools and plugins. That includes
compatibility fixtures, capability catalogs, dashboards, surface ledgers,
open-source corpus scans, Salesforce docs inventories, and generated maintenance
reports.

## Before changing source

Read [AGENTS.md](https://github.com/glade-sh/glade/blob/main/AGENTS.md) and
[AI contributor setup](https://github.com/glade-sh/glade/blob/main/docs/AI_SETUP.md).
Inspect the current branch, commit, and working tree; preserve unrelated owner
changes. Use Go from `go.mod` and `CGO_ENABLED=1` for declaration parsing.
Choose the focused validation for the changed surface before a broad release gate.

## First contribution

1. **Find the work.** Browse the
   [open issues](https://github.com/glade-sh/glade/issues), or file a
   [documentation problem](https://github.com/glade-sh/glade/issues/new?template=documentation.yml)
   or [workflow feedback](https://github.com/glade-sh/glade/issues/new?template=workflow_feedback.yml)
   for a gap you hit. Bug reports and feature requests use the
   [issue chooser](https://github.com/glade-sh/glade/issues/new/choose).
   The issue forms apply no starter label, and the project promises no response time.
2. **Set up.** Install the Go version in `go.mod` and a C compiler. Build with
   `CGO_ENABLED=1 go build -o ./bin/glade ./cmd/glade`.
3. **Run one focused test.** Run the package you will change, for example
   `CGO_ENABLED=1 go test ./internal/playground -count=1`. Then run
   `CGO_ENABLED=1 go test ./internal/repoguard -count=1`. Site changes use
   `npm --prefix site test`.
4. **Open a pull request.** Fill in the
   [pull request template](https://github.com/glade-sh/glade/blob/main/.github/PULL_REQUEST_TEMPLATE.md):
   change class, what changes for a user, the checks you ran, and any
   behavior you did not verify. Read
   [CONTRIBUTING.md](https://github.com/glade-sh/glade/blob/main/CONTRIBUTING.md)
   for the review expectations.

## Maintainer paths

<div class="docs-route-grid">
  <a class="docs-route-card" href="/maintainer/extend-runtime">
    <strong>Extend runtime support</strong>
    <span>Write the failing fixture or product test first, then patch the runtime.</span>
  </a>
  <a class="docs-route-card" href="/maintainer/glade-tools">
    <strong>glade-tools</strong>
    <span>Use the first-party toolkit for ledgers, captures, and plugin artifacts.</span>
  </a>
  <a class="docs-route-card" href="/maintainer/plugin-runtime">
    <strong>Plugin runtime</strong>
    <span>Keep plugins executable, manifest-driven, and outside the base runtime.</span>
  </a>
  <a class="docs-route-card" href="/maintainer/release">
    <strong>Release runbook</strong>
    <span>Run one proof command before product, plugin, and docs release work.</span>
  </a>
  <a class="docs-route-card" href="/maintainer/editor-extension"><strong>Develop the editor extension</strong><span>Package and validate the bundled VSIX from the checked extension source.</span></a>
</div>
