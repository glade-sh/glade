@IsTest
private class ItqDeepModsTest {
    public class Mid { private class Deeper { protected class DeepP {} static class DeepS {} } }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
