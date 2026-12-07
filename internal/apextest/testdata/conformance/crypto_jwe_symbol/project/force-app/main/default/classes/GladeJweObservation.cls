@IsTest
private class GladeJweObservation {
    // Crypto JWE symbol-availability probe, saved API 68.0. Evidence basis
    // is REFERENCE-GUIDE SIGNATURE ONLY (wave-3 signature diff over the
    // archived Apex Reference Guides, pair 67->68): System.Crypto gained
    // parseJwe(Blob) returning System.JweToken (11 getters), plus
    // generateKeyPair(String)/getPrivateKey/getPublicKey. No native row
    // exists and NO RUNTIME CLAIM is made: if the class compiles at 68, the
    // parse call itself is expected to throw on this junk blob and that
    // exception is the recorded outcome, never treated as availability
    // failure. A compile rejection at 68 (or acceptance at 67) contradicts
    // the signature diff and is a recorded answer, not a packet failure.
    @IsTest
    static void parseJweSymbolShape() {
        String observed;
        try {
            String junk = 'eyJhbGciOiJFTE0xMjgifQ.e30.';
            System.JweToken token = System.Crypto.parseJwe(Blob.valueOf(junk));
            observed = 'PARSED|algorithm=' + token.getAlgorithm()
                + '|ivBytes=' + token.getIv().size();
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'JWE_OBS|probe=parseJwe68|' + observed);
    }
}
