@IsTest
private class GpNoDefaultsTwo {
    @IsTest static void probe() {
        System.assertEquals('ok', GpMaker.make(2, false, false));
    }
}
