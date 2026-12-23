@IsTest
private class ItpProtectedModTest {
    public class Mid { protected class Deeper {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
