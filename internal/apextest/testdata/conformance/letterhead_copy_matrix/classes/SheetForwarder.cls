public class SheetForwarder {
    public static List<SObject> forward(List<SObject> items) {
        return SheetCopyService.duplicate(items);
    }
}
