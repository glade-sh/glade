# LWC bundle floor deploy

A fresh 30-day Developer scratch org on a campaign Dev Hub was created on
2026-11-24 UTC and deleted with deletion verified after the run. The capture
used Salesforce CLI 2.159.7 and the campaign capture driver. A temporary CLI
wrapper changed its scratch-org duration argument from one to 30 days; the
driver's default duration label did not reflect that override.

The deploy contained three independent synthetic quick-action bundles with
identical source and metadata except for their names and bundle API versions:
50.0, 53.0 and 54.0. The project used API 68.0. Salesforce reported a
successful deploy and a successful component result for each of the three
bundles. An anonymous control also completed. The sanitized component outcomes
are recorded in `internal/lwc/compile/testdata/conformance/bundle_floor/org.tsv`.

A separate capture on 2026-11-24 used a fresh 30-day Developer scratch org
from an environment Dev Hub and a project at API 68.0. It deployed the same
quick-action shape under the name `floor49` with metadata API 49.0 using
`sf project deploy start`. The deploy reported `Succeeded` (CLI status 0).
The scratch org deletion reported success. This observation does not establish
a 49.0 rejection; At the time of this capture, Glade rejected 49.0 as outside its supported range; it now admits that version.

A second independent verification used a fresh 30-day Developer scratch org
on an environment Dev Hub and deployed the checked-in `floor49` bundle from
a project at API 68.0. Salesforce reported deploy status `Succeeded` and a
successful `LightningComponentBundle` component result for `floor49`, with
zero component failures. Retrieving the bundle returned one metadata file
with API version 49.0. The delete command succeeded; a subsequent Dev Hub
query by the probe's unique synthetic org name returned exactly one
`ScratchOrgInfo` record with status `Deleted`.

## Modern-bundle benchmark

The hook and version-map scan were removed. A matched end-to-end check used
`BenchmarkCompilePreview` (1,000 API 67 bundles), six alternating pairs at
`-benchtime=1x`, with the same prepared LWC 9.4.3 dependencies, Go 1.27.4,
Node 22.23.5, Linux amd64, and `GOMAXPROCS=1`. The before tree was
`c9c30c3bf1`; the after tree was `d2f55f5605` plus the diagnostic-only test.
All twelve runs produced normalized artifact SHA-256
`90ff94c9f157c2709a602febe4ec0031b5e6e9d8240fee7f4625462ccbc82c9e`.

```text
benchstat                 before             after
CompilePreview sec/op     4.604 ± 58%        4.560 ± 13%  ~ (p=1.000 n=6)
CompilePreview B/op       6.842 MiB ± 0%     6.841 MiB ± 0%  -0.01% (p=0.002 n=6)
CompilePreview allocs/op  51.99k ± 0%        51.98k ± 0%  -0.02% (p=0.002 n=6)
```

Timing variation was large, so this check does not resolve a small speed
change. It verifies matching output and shows no statistically significant
end-to-end timing difference for this modern-only workload.
