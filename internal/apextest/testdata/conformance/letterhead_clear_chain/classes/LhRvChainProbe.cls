@IsTest
private class LhRvChainProbe {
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
    @IsTest
    static void shallowOfDeep() {
        // HEAD: uncatchable Internal Salesforce Error before this assertion; a returned value means Salesforce disagrees.
        System.assertEquals('INTERNAL_ERROR', partial(finish(populated('Original sheet').clone(false, true, false, false).clone(false, false, false, false))));
    }
    @IsTest
    static void deepOfShallow() {
        System.assertEquals('FIELD_INTEGRITY_EXCEPTION', partial(finish(populated('Original sheet').clone(false, false, false, false).clone(false, true, false, false))));
    }
    @IsTest
    static void listDeepClone() {
        System.assertEquals('FIELD_INTEGRITY_EXCEPTION', partial(finish(new List<SObject>{ populated('Original sheet') }.deepClone(false, false, false)[0])));
    }
    @IsTest
    static void cloneOfCleared() {
        System.assertEquals('SUCCESS', partial(clearedCopy().clone(false, false, false, false)));
    }
    @IsTest
    static void clearedOriginal() {
        System.assertEquals('FIELD_INTEGRITY_EXCEPTION', partial(finish(populated('Original sheet'))));
    }
}
