# Windows package manifests

Templates for Scoop and winget. Nothing here is submitted to a package index.
To fill them in for a release, replace `VERSION` with the version without the
`v`, and `SHA256_AMD64` and `SHA256_ARM64` with the digests of the two Windows
zip archives from that release's `SHA256SUMS.txt`.

Use them only for a release that has Windows archives.

Both install the archive as published, so the toolchain stays in `share\glade`
beside `glade.exe`. Glade uses it there because each `glade.exe` knows the file
list of its own archive; no setting is needed. `glade update` names the package
manager's own command for these installs.
