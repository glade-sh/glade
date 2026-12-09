The fixture submitted the saved custom metadata reader and two test classes for deployment at each API from 50.0 through 68.0. The capture is in commit `5c5dde830e4d1d12ff5f9bb42af1484f826b1e01`, `grid-retriage-int6/chunks/chunk-05.jsonl`, lines 172 through 190, probe `anonfixture-764bbd3e9fe45c0595e2ffdc`. The native outcomes are copied verbatim as JSON values. The reader and metadata are in `internal/apextest/testdata/conformance/metadata_language_population/project`.

At APIs 50.0 through 55.0 Salesforce reported three field reads, one inline query and two dependent class errors. At APIs 56.0 through 68.0 the test ran and reported five debug observations.

The fold27 base accepted all six rejected versions. With the field gate applied, the full staged test project reproduced all six component failures at each of those versions and the complete native method outcome at each of the other thirteen versions.

For the 13 successful methods, the saved-test debug sink returns literal pipes. The native log records each pipe as `&#124;`. Applying the grid's `apex-debug-log-pipe-entity/v1` transport to the Glade debug lines reproduced all five native lines in order at every API from 56.0 through 68.0. The method name, status, exception type and message also matched. The comparator is in `ec74ff52b5:grid-retriage-int6/tools/oracle_transport.py`.
