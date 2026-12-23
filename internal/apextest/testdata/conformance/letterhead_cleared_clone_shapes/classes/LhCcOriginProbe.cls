@IsTest
private class LhCcOriginProbe {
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
    // HEAD raises an uncatchable Internal Salesforce Error before each assertion.
    @IsTest
    static void builtInRunAs() {
        SObject item;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            item = clearedCopy();
        }
        System.assertEquals('INTERNAL_ERROR', partial(item));
    }
    @IsTest
    static void olderHelper() {
        System.assertEquals('INTERNAL_ERROR', partial(LhCcFactory.clearedCopy()));
    }
}
