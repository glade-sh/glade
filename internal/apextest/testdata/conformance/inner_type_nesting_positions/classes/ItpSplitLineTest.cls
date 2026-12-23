@IsTest
private class ItpSplitLineTest {
    public class Mid {
        private
        class Deeper {}
    }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
