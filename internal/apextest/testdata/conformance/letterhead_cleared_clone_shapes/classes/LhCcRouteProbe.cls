@IsTest
private class LhCcRouteProbe {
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
    // HEAD raises an uncatchable Internal Salesforce Error before the assertion.
    @IsTest
    static void listOne() {
        System.assertEquals('INTERNAL_ERROR', statement(new List<SObject>{ clearedCopy() }));
    }
    @IsTest
    static void listWithPopulated() {
        System.assertEquals('INTERNAL_ERROR', statement(new List<SObject>{ populated('Sheet with header'), clearedCopy() }));
    }
    @IsTest
    static void listWithAccount() {
        System.assertEquals('INTERNAL_ERROR', statement(new List<SObject>{ clearedCopy(), new Account(Name = 'Related sample') }));
    }
    @IsTest
    static void caught() {
        String outcome;
        try {
            outcome = partial(clearedCopy());
        } catch (Exception ex) {
            outcome = 'CAUGHT ' + ex.getTypeName();
        }
        System.assertEquals('INTERNAL_ERROR', outcome);
    }
}
