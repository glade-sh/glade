@IsTest
private class ItrDeepMoreModsTest {
    public class Mid { private class Deeper { final class DeepF {} transient class DeepT {} abstract virtual class DeepAV {} } }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
