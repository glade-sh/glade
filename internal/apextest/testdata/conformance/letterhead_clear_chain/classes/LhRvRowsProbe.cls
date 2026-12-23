@IsTest
private class LhRvRowsProbe {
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
    static void emptyThenCleared() {
        // HEAD: uncatchable Internal Salesforce Error before this assertion; a returned value means Salesforce disagrees.
        System.assertEquals('INTERNAL_ERROR', statement(new List<SObject>{ loaded('Empty sheet'), clearedCopy() }));
    }
    @IsTest
    static void clearedThenEmpty() {
        // HEAD: uncatchable Internal Salesforce Error before this assertion; a returned value means Salesforce disagrees.
        System.assertEquals('INTERNAL_ERROR', statement(new List<SObject>{ clearedCopy(), loaded('Empty sheet') }));
    }
    @IsTest
    static void twoCleared() {
        // HEAD: uncatchable Internal Salesforce Error before this assertion; a returned value means Salesforce disagrees.
        System.assertEquals('INTERNAL_ERROR', statement(new List<SObject>{ clearedCopy(), clearedCopy() }));
    }
    @IsTest
    static void threeCleared() {
        // HEAD: uncatchable Internal Salesforce Error before this assertion; a returned value means Salesforce disagrees.
        System.assertEquals('INTERNAL_ERROR', statement(new List<SObject>{ clearedCopy(), clearedCopy(), clearedCopy() }));
    }
}
