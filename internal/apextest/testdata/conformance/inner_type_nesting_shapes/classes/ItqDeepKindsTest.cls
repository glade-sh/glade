@IsTest
private class ItqDeepKindsTest {
    public class Mid { private class Deeper { interface DeepI {} enum DeepE { A } } }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
