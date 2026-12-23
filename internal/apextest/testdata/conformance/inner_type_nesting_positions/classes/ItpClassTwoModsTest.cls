@IsTest
private class ItpClassTwoModsTest {
    public class Mid { public virtual class Deeper {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
