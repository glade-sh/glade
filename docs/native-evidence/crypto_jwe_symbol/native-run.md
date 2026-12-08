Native provenance for
`internal/apextest/testdata/conformance/crypto_jwe_symbol`.

Salesforce Developer scratch org (campaign Dev Hub pool), capture date
2026-11-23 UTC, sf @salesforce/cli/2.159.7; the org was deleted and
verified gone after the run (RUN-FACTS.txt in the fixture).

Route: istest classes saved at 67.0 and 68.0 (per-version copies), two
cases run at both APIs. The probe class calls
`System.Crypto.parseJwe(Blob.valueOf(junk))` with two JweToken getters
inside a try/catch; the control class exercises the long-established
surface (`Crypto.generateAesKey(128)`,
`Crypto.generateDigest('SHA-256', Blob)`). The assertion-false markers
carry the observations out through the test-runner failure messages.

Native rows:

- both classes COMPILE and run at BOTH saved APIs — the archived
  67->68 Apex Reference Guide signature diff added
  `Crypto.parseJwe(Blob)`/`System.JweToken`, and the packet expected the
  67.0 copy to fail compiling; the org compiled it at 67.0 too, so the
  symbol boundary is org runtime state, not an API-version gate;
- the junk blob throws `System.SecurityException` at both APIs;
- the control reports `aesKeyBytes=16|sha256Bytes=32` at both APIs —
  the repaired control call (`generateDigest`) is the compiling native
  digest surface; the packet's original `Crypto.sha256(Blob)` does not
  exist in the archived Apex Reference Guides and was repaired before
  this run (RUN-FACTS.txt).

Variation, recorded honestly: the api68_native/crypto-jwe family
(2026-11-16, same fresh Developer shape) recorded the
`platform.encryption.apexcrypto` gate CLOSED — every parseJwe input
failed with "This crypto method is not available. Contact your
Salesforce administrator." This run reached the parser ("Invalid JWE
compact serialization. Expected 5 dot-separated parts, got 2"). The
platform varies between capture dates on the same org shape; both
families agree the call compiles at 67.0 and 68.0 and throws
`System.SecurityException`, which is what the replay
(`TestCryptoJweSymbolNativeConformance`) asserts — the exact message is
not pinned for this call.
