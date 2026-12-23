public class LhF4PlainHelper {
    public static List<SObject> deepCopies(List<SObject> items) {
        return items.deepClone(false, false, false);
    }
}
