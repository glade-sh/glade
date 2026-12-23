@IsTest
private class RsvMethodNameTest {
    static Integer outer() { return 1; }
    @IsTest static void probe() { System.assertEquals(1, outer()); }
}
