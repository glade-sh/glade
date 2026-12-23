public class PaperCopy {
    public static List<SObject> copyRows(List<SObject> items) {
        return items.deepClone(false, false, false);
    }
}
