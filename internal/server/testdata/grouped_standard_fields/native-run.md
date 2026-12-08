# Grouped standard fields in anonymous Apex

The October 12, 2026 API 68.0 anonymous recapture is recorded in
`internal/apextest/testdata/conformance/soql_selection.json` under
`ceilingOracle.uncaughtRecapture`. The four API 68.0 rows in `org.tsv` share native response
file SHA-256 `7094d729dfb3c868b810c4b000f3693d2a24b38d6ed47582ecd7c9c98bd91b20`.
Their body hashes identify the original submitted UTF-8 bodies.

The reduced bodies in `cases.tsv` exercise the same projections on Tooling
GET executeAnonymous. They check compilation, failure and the exception
message. The dynamic catch block makes a catchable exception distinguishable
from the captured uncaught exception. Response coordinates belong to the
original bodies.

The November 30, 2026 replay used the reduced bodies in a fresh Developer
scratch org through Tooling GET executeAnonymous at each API from 62.0 through
68.0. The 62.0–67.0 rows identify the original case and hash the reduced body
as submitted. The replay matched all four existing answers at 68.0. The
scratch org was deleted after capture.
