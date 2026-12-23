@IsTest
private class LhFxDeepApiProbe {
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
    // HEAD: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void deepCopyOfCleared() {
        System.assertEquals('INTERNAL_ERROR', partial(clearedCopy().clone(false, true, false, false)));
    }
    // HEAD: uncatchable System.UnexpectedException (null delegate) before the assertion.
    @IsTest
    static void listDeepCloneOfCleared() {
        System.assertEquals('INTERNAL_ERROR', partial(new List<SObject>{ clearedCopy() }.deepClone(false, false, false)[0]));
    }
    @IsTest
    static void listDeepCloneOnly() {
        List<SObject> copies = new List<SObject>{ clearedCopy() }.deepClone(false, false, false);
        System.assertEquals('CLONED', copies.size() == 1 ? 'CLONED' : 'MISSING');
    }
    // HEAD: uncatchable Internal Salesforce Error (1133912313) before the assertion.
    @IsTest
    static void originalRunAs() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            System.assertEquals('INTERNAL_ERROR', partial(clearedOriginal()));
        }
    }
}
