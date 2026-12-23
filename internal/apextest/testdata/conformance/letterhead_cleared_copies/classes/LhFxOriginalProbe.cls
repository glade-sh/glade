@IsTest
private class LhFxOriginalProbe {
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
    // HEAD: uncatchable Internal Salesforce Error (1709832719) before the assertion.
    @IsTest
    static void originalStatement() {
        System.assertEquals('INTERNAL_ERROR', statement(new List<SObject>{ clearedOriginal() }));
    }
    // HEAD: uncatchable Internal Salesforce Error (1133912313) before the assertion.
    @IsTest
    static void emptyOriginal() {
        System.assertEquals('INTERNAL_ERROR', partial(finish(loaded('Original sheet'))));
    }
    // HEAD: uncatchable Internal Salesforce Error (1133912313) before the assertion.
    @IsTest
    static void typedOriginal() {
        EnhancedLetterhead item = (EnhancedLetterhead) populated('Original sheet');
        item.clear();
        item.Name = 'Reused sheet';
        System.assertEquals('INTERNAL_ERROR', partial(item));
    }
    // HEAD: uncatchable Internal Salesforce Error (1133912313) before the assertion.
    @IsTest
    static void originalRunAs() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            System.assertEquals('INTERNAL_ERROR', partial(clearedOriginal()));
        }
    }
    @IsTest
    static void deepClearedThenShallowCleared() {
        System.assertEquals('FIELD_INTEGRITY_EXCEPTION', partial(finish(finish(populated('Original sheet').clone(false, true, false, false)).clone(false, false, false, false))));
    }
    // HEAD: uncatchable Internal Salesforce Error (1133912313) before the assertion.
    @IsTest
    static void listDeepCloneOfCleared() {
        System.assertEquals('INTERNAL_ERROR', partial(new List<SObject>{ clearedCopy() }.deepClone(false, false, false)[0]));
    }
}
