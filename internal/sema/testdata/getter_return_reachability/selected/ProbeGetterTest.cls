@IsTest
private class ProbeGetterTest {
    @IsTest static void readsReady() {
        System.assertEquals(true, new ProbeGetter().ready);
    }
}
