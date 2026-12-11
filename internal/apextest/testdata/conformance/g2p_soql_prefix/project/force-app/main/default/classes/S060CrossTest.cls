@IsTest private class S060CrossTest {
    @TestSetup static void setup() { S060Prefix.prior(); }
    @IsTest static void crossTxn() { System.assert(false, 'OUT:' + S060Prefix.crossTxn()); }
}
