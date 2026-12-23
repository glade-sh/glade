@IsTest
private class LhRvCatchProbe {
    static SObject loaded(String name) {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        item.put('Name', name);
        return item;
    }
    static SObject cleared() {
        SObject item = loaded('Original sheet');
        item.put('LetterheadHeader', 'Sample header');
        item.clear();
        item.put('Name', 'Reused sheet');
        return item;
    }
    static String partial(SObject item) {
        Database.SaveResult result = Database.insert(item, false);
        return result.isSuccess() ? 'SUCCESS' : String.valueOf(result.getErrors()[0].getStatusCode());
    }
    // HEAD: uncatchable System.UnexpectedException (null delegate) before the assertion.
    @IsTest
    static void listDeepCloneCaught() {
        String outcome;
        try {
            List<SObject> copies = new List<SObject>{ cleared() }.deepClone(false, false, false);
            outcome = 'NO_FAULT ' + copies.size();
        } catch (Exception ex) {
            outcome = 'CAUGHT ' + ex.getTypeName();
        }
        System.assertEquals('UNCATCHABLE', outcome);
    }
    // HEAD: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void deepCopyCaught() {
        String outcome;
        try {
            outcome = partial(cleared().clone(false, true, false, false));
        } catch (Exception ex) {
            outcome = 'CAUGHT ' + ex.getTypeName();
        }
        System.assertEquals('UNCATCHABLE', outcome);
    }
    // HEAD: uncatchable System.UnexpectedException (-1187295299) before the assertion.
    @IsTest
    static void copyStatementCaught() {
        String outcome;
        try {
            insert new List<SObject>{ cleared().clone(false, false, false, false) };
            outcome = 'SUCCESS';
        } catch (Exception ex) {
            outcome = 'CAUGHT ' + ex.getTypeName();
        }
        System.assertEquals('UNCATCHABLE', outcome);
    }
    // HEAD: uncatchable Internal Salesforce Error (1709832719) before the assertion.
    @IsTest
    static void originalStatementCaught() {
        String outcome;
        try {
            insert new List<SObject>{ cleared() };
            outcome = 'SUCCESS';
        } catch (Exception ex) {
            outcome = 'CAUGHT ' + ex.getTypeName();
        }
        System.assertEquals('UNCATCHABLE', outcome);
    }
}
