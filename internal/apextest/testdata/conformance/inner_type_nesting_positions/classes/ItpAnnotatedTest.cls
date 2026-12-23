@IsTest
private class ItpAnnotatedTest {
    public class Mid {
        @TestVisible
        private class Deeper {}
    }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
