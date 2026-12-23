@IsTest
private class RsvInnerUpperTest {
    public class OUTER {}
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
