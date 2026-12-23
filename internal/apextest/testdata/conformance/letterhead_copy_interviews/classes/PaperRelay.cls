public class PaperRelay {
    public static List<SObject> forward(List<SObject> items) {
        return PaperCopy.copyRows(items);
    }
}
