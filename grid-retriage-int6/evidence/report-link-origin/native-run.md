# Report-link origin in an Apex test

Salesforce and pinned Glade produced the same HTTPS classifications in the owned
test at Apex class APIs 62.0, 67.0 and 68.0. The package-qualified service
still needs a native capture.

| Origin passed to the owned producer | Link (org hostname omitted) | Absolute HTTPS |
| --- | --- | --- |
| `URL.getOrgDomainUrl().toExternalForm()` | `<org origin>/probe-report` | true |
| `https://reports.example.invalid` | `https://reports.example.invalid/probe-report` | true |
| Empty string | `/probe-report` | false |

The test calls the public Apex org-domain API before invoking the producer.
The caller passes the origin explicitly. The owned producer concatenates it
with the fixed leaf. All three results were non-null.

## Native capture

The scratch org used Developer Edition defaults, no extra features or settings,
and zero installed packages. The class ran synchronously with default test data
isolation. Each version selected and passed one method that exercised all three
origins in one invocation. The Tooling API confirmed the deployed class versions.

The source and metadata in this directory are the API 62.0 pair. For 67.0 and
68.0, substitute the version suffix in the class and filenames and the version
in the metadata. Deploy the pairs in a Salesforce DX project's classes directory.
Run the following command once per class with the corresponding version suffix
and the authorized scratch org selected.

```sh
sf apex run test --tests ReportLinkProbe62.compareOrigins --synchronous --json
```

[cases.tsv](cases.tsv) lists the inputs. [org.tsv](org.tsv) records the method's
debug rows and their log start times. The capture decoded the pipe delimiter
from the Apex logs and kept the Boolean comparisons. Each row verifies the full
assembled string against the independent origin input plus the leaf, so the
org hostname can be omitted.

## Pinned comparison

Built the CLI with CGO from `e15f33b0d4587649bac58b319829bd2ef8fb708f`.
Ran the same DX source and metadata with default Glade org-domain settings.
Each class passed its non-null, exact-string and HTTPS assertions. The command
below shows the API 62.0 selection. The other two runs selected their
corresponding classes.

```sh
glade test --project "$probe" --no-cache --no-serve \
  --class ReportLinkProbe62 --method compareOrigins --trace "$probe/trace62.json" --json
```

## Missing package observation

The checkout supplies neither a callable service fixture nor the package's
origin-input contract. A native comparison needs the matching package version
installed, its documented report-link entry point and origin input or setting,
and the feature, license and configuration used by the failing caller.

In one owned `@IsTest` method at the failing caller's API version, read
`URL.getOrgDomainUrl().toExternalForm()` independently. Invoke the package
entry point for the same report with that value and then with an empty origin,
holding the report and other settings fixed. Record where each input was set,
whether the returned link is null, whether it starts with HTTPS, and its
origin and leaf relative to the independent input. Identify which component
chooses the effective origin and any public platform API it uses. The owned
capture establishes these facts only for the test producer.

## Verification

`CGO_ENABLED=1 go build -p 2 ./...` and `CGO_ENABLED=1 go vet -p 2 ./...`
passed. The named VM and runner tests both passed with the following command.

```sh
CGO_ENABLED=1 go test -p 2 -timeout=0 -count=1 \
  -run '^(TestExecURLCanonicalOrgOriginAPI67|TestURLDomainOrgConformance)$' \
  ./internal/vm ./internal/apextest
```

The evidence changes contain no Go files to format. The scratch org was deleted,
and a subsequent org listing confirmed it was no longer active.

`CGO_ENABLED=1 go test -p 2 -count=1 ./internal/repoguard` failed
`TestPublicReleaseData`. Running that test on the untouched pin reproduced
the same four findings at the same locations, all outside this evidence.
