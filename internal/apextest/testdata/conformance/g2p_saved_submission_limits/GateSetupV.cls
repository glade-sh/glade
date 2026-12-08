@IsTest private class GateSetupV {
    @TestSetup static void seed() {
        for (Integer i=0; i<101; i++) { List<Account> rows = [SELECT Id FROM Account LIMIT 1]; }
    }
    @IsTest static void first() { System.assert(false, 'OBS|first ran'); }
    @IsTest static void second() { System.assert(false, 'OBS|second ran'); }
}
