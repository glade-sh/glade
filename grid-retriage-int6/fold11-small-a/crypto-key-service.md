# JWE part count before the key-service gate

Chunk 08 holds the saved `GladeJweObservation.parseJweSymbolShape` test at
API 50.0 through 68.0. Exact replay compared 19 keys, fixed 19, and left none
open.

The grid org is a Developer scratch org created without features. It ran the
`@IsTest` method, and every native row reached the JWE parser:
`eyJhbGciOiJFTE0xMjgifQ.e30.` fails with "Invalid JWE compact serialization.
Expected 5 dot-separated parts, got 2". The trailing empty part is not
counted. Glade closed the key-service gate first and reported "This crypto
method is not available".

The anonymous `api68_native/crypto-jwe` capture recorded the closed gate for
every parseJwe input. The saved `crypto_jwe_symbol` `@IsTest` capture
recorded the parser. A saved `@IsTest` method without PlatformEncryption now
runs the part count check before the gate. Anonymous Apex keeps the gate.
Inputs over the size limit, with five parts, or with no nonempty part also
keep the gate, because no row shows them without PlatformEncryption.

Focused tests: `TestCryptoParseJwePartCountBeforeGateInTests`,
`TestCryptoJweSymbolNativeConformance`, `TestAPI68NativeSurfacesIsTestRoute`,
`TestAPI68NativeCaptureConformance` and
`TestAPI68NativeSecondPassConformance` in `internal/apextest`. Also the
`Crypto|Jwe` tests in `internal/vm`.
