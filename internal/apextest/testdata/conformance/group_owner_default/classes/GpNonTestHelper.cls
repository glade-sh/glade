@IsTest
private class GpNonTestHelper {
    @IsTest static void probe() {
        System.assertEquals('ok', GpPlainMaker.make());
    }
}
