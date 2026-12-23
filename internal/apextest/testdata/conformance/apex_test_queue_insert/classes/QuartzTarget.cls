@IsTest
private class QuartzTarget {
    @IsTest static void example() {
        System.assertEquals(true, Test.isRunningTest());
    }
}
