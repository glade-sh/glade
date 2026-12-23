@IsTest
private class ItqCommentShapesTest {
    public class Mid {
        private /* first
           second */ class DeepA {}
        private // trailing
        class DeepB {}
        /* lead */ private /* mid */ interface DeepC {}
    }
    @IsTest static void probe() { System.assertEquals(1, 1); }
}
