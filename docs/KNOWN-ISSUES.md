# Glade v0.4.0 known issues

## Apex test heap limit

`glade test` defaults to permissive governor limits. A test can exceed the heap
limit and still pass locally. Run `glade test --project . --limit-mode strict`
to enforce the supported limits. In v0.4.0 strict heap accounting can be slow
for large static collections. Exact test heap accounting is targeted for
v0.4.1. Validate heap-sensitive tests on Salesforce.

## VS Code local data export

In v0.4.0, choosing the active SQLite database or one of its companion files
as the destination for **Glade: Export Local Data Environment** can overwrite
local data. Choose a new `.json` file outside the database directory. The
v0.4.1 fix requires a new export filename and protects SQLite companion files.

## Windows

v0.4.0 ships native archives for macOS and Linux on amd64 and arm64. There is
no native Windows archive or Windows installer. A source checkout can also
fail on a Windows filesystem because an Apex test fixture has a directory
named `aux`, a reserved Windows device name. For a source trial under WSL,
keep the checkout on the Linux filesystem. The v0.4.0 walkthrough has not
been verified on Windows or WSL.

## Saved-class Iterable instanceof diagnostic

The `instanceof` diagnostic for a saved-class Iterable at API 60.0 and 61.0 has no native capture yet, so the test does not assert its expectation. A native capture is planned for v0.4.1.
