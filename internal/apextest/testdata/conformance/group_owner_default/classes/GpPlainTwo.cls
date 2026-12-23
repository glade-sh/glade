@IsTest
private class GpPlainTwo {
    @IsTest static void probe() {
        System.assertEquals('ok', GpMaker.make(2, true, false));
    }
}
