@IsTest
private class GladeCryptoControl {
    // Compile control for the JWE probe: uses only long-established Crypto
    // methods that must compile at BOTH saved APIs 67.0 and 68.0. If this
    // class fails to compile, the run is infrastructure, never an answer
    // about parseJwe.
    @IsTest
    static void existingCryptoSurface() {
        String observed;
        try {
            Blob key = Crypto.generateAesKey(128);
            Blob digest = Crypto.generateDigest('SHA-256', Blob.valueOf('glade-jwe-control'));
            observed = 'OK|aesKeyBytes=' + key.size() + '|sha256Bytes=' + digest.size();
        } catch (Exception e) {
            observed = 'EXC|' + e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'JWE_OBS|probe=cryptoControl|' + observed);
    }
}
