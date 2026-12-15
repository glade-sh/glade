# Glade v0.4.0 launch post draft

Glade v0.4.0 expands what you can check locally in a Salesforce DX project.
The release covers more captured async Apex and versioned REST query behavior.
`glade doctor` reports both the Apex API version your project requests and
the effective version Glade uses.

If you are upgrading from v0.3.x, stop local Glade servers and test daemons,
back up your SQLite databases, and update the CLI and toolchain together.
Then run `glade doctor`, `glade check`, and `glade test` on your project.
[Upgrade guide](v040-upgrade.md)

Use the release notes and conformance report to check which API versions and
routes the local tests cover. Validate deployments, live authentication,
and hosted services on Salesforce.
[Release notes](../RELEASE_NOTES.md#v040) ·
[API conformance report](../conformance/v040-apiver-gaps.md)
