@IsTest
private class ItpCommentTest {
    public class Mid { private /* note */ class Deeper {} }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
