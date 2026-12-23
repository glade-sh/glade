@IsTest
private class RsvFieldTest {
    static Integer outer = 1;
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
