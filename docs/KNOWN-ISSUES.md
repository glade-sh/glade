# Glade v0.4.1 known issues

## Apex test heap limit

In v0.4.1, `glade test` enforces governor limits by default again, including
the heap limit. Strict heap accounting can make tests that build large
collections run noticeably slower than a permissive run. Use
`glade test --project . --limit-mode permissive` for faster iteration, then
rerun in the default strict mode. Validate heap-sensitive tests on Salesforce.

## DataWeave and Slack

DataWeave and Slack are unsupported in v0.4.1. Apex that calls DataWeave
scripts or Slack services cannot run locally. The native DataWeave runtime is
targeted for v0.4.2.

## Windows

v0.4.1 ships native archives for macOS and Linux on amd64 and arm64. There is
no native Windows archive or Windows installer. A source checkout can also
fail on a Windows filesystem because an Apex test fixture has a directory
named `aux`, a reserved Windows device name. For a source trial under WSL,
keep the checkout on the Linux filesystem. The v0.4.1 walkthrough has not
been verified on Windows or WSL.
