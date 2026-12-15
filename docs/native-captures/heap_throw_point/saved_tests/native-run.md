# Saved Apex heap checkpoints

The 2026-12-02 scratch capture ran the five fixture classes at each integer
API from 50.0 through 68.0. Both the project API and the class metadata used
the version under test. The capture record includes the commands and confirms
that the creating Dev Hub verified scratch org deletion. [Run facts](../../../../internal/apextest/testdata/conformance/heap_throw_point/RUN-FACTS.txt)

In `org.tsv`, the `sync-class` results include nine checkpoint assertions
covering Blob, List and Map on synchronous, future and queueable routes. Three
additional assertions report Blob completion on those routes. All 228 full
outcomes agree with the native release-grid payloads. Six List and Map limit
exceptions at each API provide rejection controls. [Native results](../../../../internal/apextest/testdata/conformance/heap_throw_point/saved_tests/org.tsv)

On rolling-043, run `CGO_ENABLED=1 go test ./internal/apextest -count=1 -run
'^Test(SyncHeapGrowthFromCheckpointToThrow|SavedHeapEntryCaptures|NamedHeapThrowMessages)$'`
from the repository root. The synchronous growth test covers Blob, List and
Map at all 19 APIs. The capture comparison checks every field in the 171
paired checkpoint messages and all 114 low-entry List and Map exceptions.
The named test replays the six List and Map throws for each API with the
default baseline and with `test.heapBaselineBytes: 990` for the high-entry
recapture. [Paired throw captures](../../../../internal/apextest/testdata/conformance/heap_throw_point/recapture/org.tsv)

The saved-class checkpoint grid can also be replayed with
`CGO_ENABLED=1 go test ./internal/apextest -run '^TestSavedHeapCheckpointReadings$' -count=1`.

The historical low-entry candidate at commit `07ba7bbad` replayed 228
assertion messages and 114 exceptions. Its command was
`CGO_ENABLED=1 go test ./internal/apextest -count=1 -run '^TestSavedHeapCheckpoint(Readings|DiskCache)$'`.

## December 4 replay

One Developer scratch org used the current release and the API feature, with
no other requested features or settings. Its creating hub verified deletion.
The first reading of the unchanged one-line anonymous entry was 991 bytes at
62.0, 67.0 and 68.0. The earlier capture of that source read 175. Tooling and
SOAP anonymous executions, synchronous named tests, and check-only named
deployments reproduced the archived direct-growth throws. The December 3
capture did not record a provisioning difference that explains the additional
816 bytes. The 47-case Glade test project also includes statics from unrelated
classes. Its eleven initial Integer and string pairs and one additional string
total 158 bytes, of which 14 belong to the individual Queueable and future
cases.

The replay used the bodies, class metadata versions and method names in the
original fixtures. All 44 repeated heap-limit messages matched the archive.
The saved TCROSS throws and anonymous ASTOP2 checkpoints also matched the
archive at all three APIs. CPU fields are the readings from this run.
[December 4 results](../../../../internal/apextest/testdata/conformance/heap_throw_point/round3.tsv)

The direct-call controls use the nulls worker and measureDirect driver in
queueable_context/sources.json. At API 62 flatw and flatd replace newlines in
the worker or driver with spaces. The plain, field and empty workers omit the
Queueable interface and declare execute(QueueableContext), measure(Object) or
measure() respectively. Their drivers replace the enqueue statement on the
same line with System.assert(true). Invoke the worker directly with null or
without arguments, both anonymously and from the saved direct() method.

A second Developer scratch org with the same recorded provisioning settings
landed on a different signup instance. Its one-line anonymous control read
175 bytes at API 62. Its creating hub verified deletion. The high and low
columns preserve the two orgs' raw messages. A dash means that the case was
not run in that org. At API 62.0 the low-entry candidate read 175 bytes and fold28 reads 0. In ASTOP2 the
high-entry transaction reached the target with 120 fine allocations and the
low-entry transaction took 121. Both terminated at the checkpoint. To replay the low-entry candidate’s anonymous entry and cutoff checks, run `CGO_ENABLED=1 go test -p 2 ./internal/apextest -count=1 -run '^Test(AnonymousHeapEntry|HeapThreshold)NativeConformance$'` at `07ba7bbad`. The high-entry column records the native observations. The selector for that condition remains unknown.

The saved TCROSS low-entry throws were 52,424,495 bytes at API 62.0 and
52,420,472 at APIs 67.0 and 68.0. The high-entry readings were 52,424,304
and 52,421,288 respectively. Scheduled SCH60 and Batch B60 have only archived
readings at APIs 62.0 and 67.0. Their merge-base replays fall short by 956
and 1,021 bytes respectively. Exact replay of those four controls remains open
pending a matching capture. [Archived Scheduled and Batch results](../../../../internal/apextest/testdata/conformance/heap_limits.json)
