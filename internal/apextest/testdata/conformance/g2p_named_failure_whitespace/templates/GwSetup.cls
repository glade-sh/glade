@IsTest
private class GwSetup {
    @TestSetup static void seed() { System.assert(false, '  setup  '); }
    @IsTest static void fromSetup() { System.assert(true); }
}
