public with sharing class LhF4WithSharingHelper {
    public static List<SObject> deepCopies(List<SObject> items) {
        return items.deepClone(false, false, false);
    }
}
