The anonymous iterator probe uses the List<subclass> instanceof Iterable<base> expression from api59_60_gates. The pipe probe distinguishes a literal pipe from literal entity text.

Captured 2026-12-02 in a campaign Developer scratch org. Each .apex file ran through Tooling GET /services/data/v{api}/tooling/executeAnonymous at every API from 50.0 through 68.0. The message column contains exceptionMessage for a compiled block and compileProblem otherwise. No probe issues DML.

For every iterator runtime failure (50.0 through 59.0) and the pipe controls at 59.0, 60.0 and 68.0, sf apex run --api-version {api} --file {probe}.apex --json also supplied the raw FATAL_ERROR log payload. Its structured exceptionMessage matched Tooling. A log cell of `n/a` indicates that no raw payload was captured.

At 481bd978734143cf23a5b74ae4d25d65e2d151eb, glade exec --project {project} --json --debug-log {log} with the project sourceApiVersion set to each row's API returned the exact iterator exception and FATAL_ERROR payload at 50.0 through 59.0. At 60.0 through 68.0 it reported the same compile problem at the same line and column. Comparing the native exception with the Glade log reproduces the reported delimiter difference at all ten affected versions.

The pipe control's structured messages matched at all 19 versions. The sampled native raw logs render a pipe and literal &#124; identically. Glade disambiguates the latter as &#38;#124; in its marked raw log, which its parser decodes back to literal &#124;. The iterator probe contains only a pipe.

The final CLI reproduced all 38 baseline results.

Fixture directory: `internal/apextest/testdata/conformance/api59_60_gates/anonymous_iterator`.
