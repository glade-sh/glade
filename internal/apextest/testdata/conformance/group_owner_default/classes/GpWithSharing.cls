@IsTest
private class GpWithSharing {
    @IsTest static void probe() {
        System.assertEquals('ok', GpSharedMaker.make());
    }
}
