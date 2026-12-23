@IsTest
private class RsvInnerClassTest {
    public class Outer {}
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
