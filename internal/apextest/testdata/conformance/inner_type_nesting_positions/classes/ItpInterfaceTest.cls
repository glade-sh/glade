@IsTest
private class ItpInterfaceTest {
    public class Mid { public interface Deeper {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
