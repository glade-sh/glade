@IsTest
private class SampleStaticScope {
    private Id makeRecord() { return null; }

    @IsTest static void callsHelper() {
        Id result = new SampleStaticScope().makeRecord();
        System.assertEquals(null, result);
    }

    @IsTest static void callsThroughInstance() {
        System.assertEquals(null, new SampleStaticScope().makeRecord());
    }
}
