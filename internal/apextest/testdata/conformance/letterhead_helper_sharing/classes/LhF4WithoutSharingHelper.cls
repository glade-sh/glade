public without sharing class LhF4WithoutSharingHelper {
    public static List<SObject> deepCopies(List<SObject> items) {
        return items.deepClone(false, false, false);
    }
}
