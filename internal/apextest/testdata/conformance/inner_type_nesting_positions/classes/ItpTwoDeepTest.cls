@IsTest
private class ItpTwoDeepTest {
    public class Mid { private class DeepA {} private class DeepB {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
