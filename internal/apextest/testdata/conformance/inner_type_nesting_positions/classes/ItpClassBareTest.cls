@IsTest
private class ItpClassBareTest {
    public class Mid { class Deeper {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
