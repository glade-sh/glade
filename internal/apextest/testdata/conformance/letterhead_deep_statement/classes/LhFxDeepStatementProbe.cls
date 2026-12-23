@IsTest
private class LhFxDeepStatementProbe {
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
    static SObject cleared() {
        SObject item = populated('Original sheet');
        item.clear();
        item.put('Name', 'Reused sheet');
        return item;
    }
    static SObject clearedCopy() {
        SObject copy = populated('Original sheet').clone(false, false, false, false);
        copy.clear();
        copy.put('Name', 'Reused copy');
        return copy;
    }
    static SObject copy() {
        return cleared().clone(false, false, false, false);
    }
    static SObject deep() {
        return cleared().clone(false, true, false, false);
    }
    static String statement(List<SObject> items) {
        try {
            insert items;
            return 'SUCCESS';
        } catch (DmlException ex) {
            return ex.getNumDml() + ' ' + ex.getDmlIndex(0) + ' ' + String.valueOf(ex.getDmlType(0));
        }
    }
    // HEAD after this fix: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void deepAlone() {
        System.assertEquals('HEAD_M1845616714', statement(new List<SObject>{ deep() }));
    }
    // HEAD after this fix: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void copyThenDeep() {
        System.assertEquals('HEAD_M1845616714', statement(new List<SObject>{ copy(), deep() }));
    }
    // HEAD after this fix: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void clearedThenDeep() {
        System.assertEquals('HEAD_M1845616714', statement(new List<SObject>{ cleared(), deep() }));
    }
    // HEAD after this fix: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void deepThenCleared() {
        System.assertEquals('HEAD_M1845616714', statement(new List<SObject>{ deep(), cleared() }));
    }
    // HEAD after this fix: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void clearedCopyThenDeep() {
        System.assertEquals('HEAD_M1845616714', statement(new List<SObject>{ cleared(), copy(), deep() }));
    }
    // HEAD after this fix: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void deepOfClearedCopyAlone() {
        System.assertEquals('HEAD_M1845616714', statement(new List<SObject>{ clearedCopy().clone(false, true, false, false) }));
    }
    // HEAD: uncatchable Internal Salesforce Error (1709832719) before the assertion.
    @IsTest
    static void twoCleared() {
        System.assertEquals('HEAD_1709832719', statement(new List<SObject>{ cleared(), cleared() }));
    }
}
