@IsTest
private class LhCcCloneProbe {
    static SObject loaded(String name) {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        item.put('Name', name);
        return item;
    }
    static SObject populated(String name) {
        SObject item = loaded(name);
        item.put('LetterheadHeader', 'Sample header');
        return item;
    }
    static SObject clearedCopy() {
        SObject copy = populated('Original sheet').clone(false, false, false, false);
        copy.clear();
        copy.put('Name', 'Reused copy');
        return copy;
    }
    static String partial(SObject item) {
        Database.SaveResult result = Database.insert(item, false);
        return result.isSuccess() ? 'SUCCESS' : String.valueOf(result.getErrors()[0].getStatusCode());
    }
    static String statement(List<SObject> items) {
        try {
            insert items;
            return 'SUCCESS';
        } catch (DmlException ex) {
            return String.valueOf(ex.getDmlType(0));
        }
    }
    static SObject finish(SObject copy) {
        copy.clear();
        copy.put('Name', 'Reused copy');
        return copy;
    }
    // HEAD raises an uncatchable Internal Salesforce Error before each assertion.
    @IsTest
    static void noArgs() {
        System.assertEquals('INTERNAL_ERROR', partial(finish(populated('Original sheet').clone())));
    }
    @IsTest
    static void preserveId() {
        System.assertEquals('INTERNAL_ERROR', partial(finish(populated('Original sheet').clone(true, false, false, false))));
    }
    @IsTest
    static void deep() {
        System.assertEquals('INTERNAL_ERROR', partial(finish(populated('Original sheet').clone(false, true, false, false))));
    }
    @IsTest
    static void emptyOriginal() {
        System.assertEquals('INTERNAL_ERROR', partial(finish(loaded('Original sheet').clone(false, false, false, false))));
    }
    @IsTest
    static void cloneTwice() {
        System.assertEquals('INTERNAL_ERROR', partial(finish(populated('Original sheet').clone(false, false, false, false).clone(false, false, false, false))));
    }
    @IsTest
    static void typedField() {
        EnhancedLetterhead copy = (EnhancedLetterhead) populated('Original sheet').clone(false, false, false, false);
        copy.clear();
        copy.Name = 'Reused copy';
        System.assertEquals('INTERNAL_ERROR', partial(copy));
    }
}
