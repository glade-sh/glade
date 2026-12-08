public class NprvPublishWrapper {
    public static void invoke(Boolean publishValue) {
        if (publishValue) {
            NprvPublishLeaf.invoke();
        }
    }
}
