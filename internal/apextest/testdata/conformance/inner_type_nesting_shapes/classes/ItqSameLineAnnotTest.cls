@IsTest
private class ItqSameLineAnnotTest {
    public class Mid { @TestVisible private class Deeper {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
