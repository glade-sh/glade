# Glade v0.4.0 release dry run

The dry run started from `origin/int6-fold9-candidate` at
`761a77253f5ec15e63ba0d44626e6fd08b963228` on `rel-v040-dryrun`.
The snapshot binary was built from clean commit
`71894dadeb60755bb36e057444cd409e10a5eef5` with Go 1.27.4, CGO enabled,
and Node 22.23.5 for the shared payload. The report was committed after the build.

## Salesforce alignment

Before packaging, the candidate's GitHub check runs showed zero
`Salesforce Correctness` results. The workspace had no Salesforce CLI or
authenticated org state, so live parity remains unverified. The checked-in
Salesforce-derived `TestIntegerMemberBoundaryDiagnostics` passed for API
62.0, 65.0, 66.0, 67.0, and 68.0 on both the anonymous and named Apex routes.

## Local artifacts

`scripts/release-build.sh shared-payload` and `scripts/release-build.sh platform`
ran with `VERSION=v0.4.0` and `RELEASE_CHANNEL=snapshot`. They produced the LWC
and VS Code payload, native archive, checksums, release manifests, and local
index. The payload and archive checksums passed. The pinned CycloneDX tool
and `scripts/release-bundle.py` produced an SBOM with 131 components and a
local artifact bundle. The bundle's second run verified the existing contents.

| Artifact | SHA-256 |
| --- | --- |
| `glade-shared-payload.tar.gz` | `42f8bc89d2b0967672b4423b3194e5d0e7b36778cb4d2408145e066a6b85f67c` |
| `glade_v0.4.0_linux_amd64.tar.gz` | `2438db8d0f01eb9b45fa7d05283431300264989b7a978a1153c92eac4f59e54d` |
| `glade_v0.4.0_linux_amd64.tar.gz.sbom.json` | `34108e390b7587a6d7b834a2d9219eb8e1df47349e837f164d480e16be5c6f12` |
| `glade-release-artifacts-v0.4.0.tar.gz` | `1ff86c8324f8907463c8cfd34623ef43cffaa0e4172523d3076d72b3009c7e17` |

## Verification

- The regression test reproduced the candidate's missing commit and ABI
  metadata in `--version`. The fix exposes the metadata in `--version` and
  `version --json`. The focused CLI and repository checks passed.
- The unpacked binary reported `v0.4.0`, the full build commit above,
  `sema-v105`, and `salesforce-platform-v82`. Its JSON agreed, and
  `go version -m` confirmed the matching revision and `vcs.modified=false`.
- A standalone copy of the binary started with an empty HOME and no toolchain.
  `glade toolchain install --from <unpacked>/share/glade` installed the LWC
  toolchain. `glade toolchain status --json` then reported `ok (global)` at
  `$HOME/.local/share/glade`.
- In a fresh Salesforce DX project at API 67.0, `init`, `config validate`,
  `doctor`, `parse`, `check`, `exec`, and `test` passed. Doctor reported
  `Ready.` and `parserOK: true`, check returned zero diagnostics, and the
  single Apex test passed.
- `scripts/smoke-distribution.sh` passed against the generated distribution,
  including its runtime smoke.

The local run covered Linux amd64. Linux arm64, macOS, and hosted release
attestations remain unverified. All artifacts were generated locally, with no
release tag, artifact upload, or GitHub Actions invocation.
