@IsTest
private class PtrRunAsLow {
    @IsTest static void probe() {
        System.assertEquals('ok;ok;ok;ok;ok', PtrBodies.runAs());
    }
}
