@IsTest private class LarchSetupTest {
    @TestSetup static void setup() {
        for (Integer i=0; i<101; i++) {
            List<Account> rows = [SELECT Id FROM Account LIMIT 1];
        }
    }
    @IsTest static void alpha() {}
    @IsTest static void beta() {}
}
