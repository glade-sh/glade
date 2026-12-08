public class NprvFileLeaf {
    public static Integer invoke() {
        return EventBus.publish(new List<NprvCliControl__e>()).size();
    }
}
