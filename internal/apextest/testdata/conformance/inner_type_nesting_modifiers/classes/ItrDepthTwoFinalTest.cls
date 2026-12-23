@IsTest
private class ItrDepthTwoFinalTest {
    public class Mid { final class DeepF {} public static final class DeepSF {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
