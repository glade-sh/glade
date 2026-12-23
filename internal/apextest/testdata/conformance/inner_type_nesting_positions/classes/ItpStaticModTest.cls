@IsTest
private class ItpStaticModTest {
    public class Mid { private static class Deeper {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
