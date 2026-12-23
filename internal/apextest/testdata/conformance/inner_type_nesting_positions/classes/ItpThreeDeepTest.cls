@IsTest
private class ItpThreeDeepTest {
    public class Mid { private class Deeper { private class Deepest {} } }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
