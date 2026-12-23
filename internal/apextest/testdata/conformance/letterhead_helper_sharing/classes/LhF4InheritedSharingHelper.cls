public inherited sharing class LhF4InheritedSharingHelper {
    public static List<SObject> deepCopies(List<SObject> items) {
        return items.deepClone(false, false, false);
    }
}
