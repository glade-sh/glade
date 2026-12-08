public class NprvPublishLeaf {
    public static void invoke() {
        EventBus.publish(NprvPublishArg.value());
    }
}
