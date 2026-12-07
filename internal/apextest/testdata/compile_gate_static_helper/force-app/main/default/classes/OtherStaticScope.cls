@IsTest
private class OtherStaticScope {
    private static Id makeRecord() { return null; }

    @IsTest static void callsStaticHelper() {
        System.assertEquals(null, makeRecord());
    }
}
