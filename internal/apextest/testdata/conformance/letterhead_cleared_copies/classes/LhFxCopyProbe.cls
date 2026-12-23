@IsTest
private class LhFxCopyProbe {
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
    static SObject finish(SObject copy) {
        copy.clear();
        copy.put('Name', 'Reused copy');
        return copy;
    }
    static SObject clearedCopy() {
        return finish(populated('Original sheet').clone(false, false, false, false));
    }
    static SObject clearedOriginal() {
        return finish(populated('Original sheet'));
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
            return ex.getNumDml() + ' ' + ex.getDmlIndex(0) + ' ' + String.valueOf(ex.getDmlType(0));
        }
    }
    // HEAD: uncatchable System.UnexpectedException (-1187295299) before the assertion.
    @IsTest
    static void copyOfClearedOriginal() {
        System.assertEquals('INTERNAL_ERROR', partial(clearedOriginal().clone(false, false, false, false)));
    }
    // HEAD: uncatchable System.UnexpectedException (-1187295299) before the assertion.
    @IsTest
    static void noArgsCopy() {
        System.assertEquals('INTERNAL_ERROR', partial(clearedCopy().clone()));
    }
    @IsTest
    static void copyStatement() {
        System.assertEquals('SUCCESS', statement(new List<SObject>{ clearedCopy().clone(false, false, false, false) }));
    }
    @IsTest
    static void copyOfCopy() {
        System.assertEquals('SUCCESS', partial(clearedCopy().clone(false, false, false, false).clone(false, false, false, false)));
    }
    @IsTest
    static void deepCopyOfCleared() {
        System.assertEquals('SUCCESS', partial(clearedCopy().clone(false, true, false, false)));
    }
    @IsTest
    static void copyCaught() {
        String outcome;
        try {
            outcome = partial(clearedCopy().clone(false, false, false, false));
        } catch (Exception ex) {
            outcome = 'CAUGHT ' + ex.getTypeName();
        }
        // HEAD: uncatchable System.UnexpectedException before the assertion.
        System.assertEquals('INTERNAL_ERROR', outcome);
    }
}
