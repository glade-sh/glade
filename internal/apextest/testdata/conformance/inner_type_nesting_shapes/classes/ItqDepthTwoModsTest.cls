@IsTest
private class ItqDepthTwoModsTest {
    public class Mid { transient class DeepT {} public abstract virtual class DeepAV {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
