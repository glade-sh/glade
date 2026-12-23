@IsTest
private class ItpEnumTest {
    public class Mid { public enum Deeper { A } }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
