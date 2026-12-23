public class SheetCopyService {
    public static List<SObject> duplicate(List<SObject> items) {
        return items.deepClone(false, false, false);
    }
    public static List<SObject> defaults(List<SObject> items) {
        return items.deepClone();
    }
    public static List<EnhancedLetterhead> typed(List<EnhancedLetterhead> items) {
        return items.deepClone(true, true, true);
    }
}
