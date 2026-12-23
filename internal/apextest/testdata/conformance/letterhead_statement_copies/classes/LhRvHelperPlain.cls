public class LhRvHelperPlain {
    public static List<SObject> deepCopies(List<SObject> items) {
        return items.deepClone(false, false, false);
    }
    public static SObject copy(SObject item) {
        return item.clone(false, false, false, false);
    }
    public static SObject emptied(SObject item) {
        item.clear();
        item.put('Name', 'Reused sheet');
        return item;
    }
}
