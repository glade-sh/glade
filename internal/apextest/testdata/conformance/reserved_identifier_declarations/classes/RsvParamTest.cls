@IsTest
private class RsvParamTest {
    static Integer twice(Integer outer) { return outer * 2; }
    @IsTest static void probe() { System.assertEquals(2, twice(1)); }
}
