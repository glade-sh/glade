@IsTest
public with sharing class SheetScopedWriter {
    public static String saveRows(List<SObject> items) {
        insert items;
        return 'SUCCESS';
    }
}
