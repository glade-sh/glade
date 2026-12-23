@IsTest
private class GpPlainOne {
    @IsTest static void probe() {
        System.assertEquals('ok', GpMaker.make(1, true, false));
    }
}
