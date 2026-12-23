@IsTest
private class GpSystemTwo {
    @IsTest static void probe() {
        System.assertEquals('ok', GpMaker.make(2, true, true));
    }
}
