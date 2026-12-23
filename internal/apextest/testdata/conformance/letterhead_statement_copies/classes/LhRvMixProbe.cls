@IsTest
private class LhRvMixProbe {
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
    static void clearedThenCopy() {
        System.assertEquals('HEAD_1709832719', statement(new List<SObject>{ cleared(), cleared().clone(false, false, false, false) }));
    }
    // HEAD: uncatchable System.UnexpectedException (-1187295299) before the assertion.
    @IsTest
    static void copyThenCleared() {
        System.assertEquals('HEAD_M1187295299', statement(new List<SObject>{ cleared().clone(false, false, false, false), cleared() }));
    }
    // HEAD: uncatchable System.UnexpectedException (-1187295299) before the assertion.
    @IsTest
    static void twoCopies() {
        System.assertEquals('HEAD_M1187295299', statement(new List<SObject>{ cleared().clone(false, false, false, false), cleared().clone(false, false, false, false) }));
    }
    // HEAD: uncatchable System.UnexpectedException (-1187295299) before the assertion.
    @IsTest
    static void deepCopyThenCopy() {
        System.assertEquals('HEAD_M1187295299', statement(new List<SObject>{ cleared().clone(false, true, false, false), cleared().clone(false, false, false, false) }));
    }
    // HEAD: uncatchable System.UnexpectedException (null delegate) before the assertion.
    @IsTest
    static void listDeepCloneTwo() {
        List<SObject> copies = new List<SObject>{ populated('Plain sheet'), cleared() }.deepClone(false, false, false);
        System.assertEquals('HEAD_NULL_DELEGATE', 'NO_FAULT ' + copies.size());
    }
    // HEAD: uncatchable System.UnexpectedException (null delegate) before the assertion.
    @IsTest
    static void listDeepCloneThree() {
        List<SObject> copies = new List<SObject>{ cleared(), cleared(), populated('Plain sheet') }.deepClone(false, false, false);
        System.assertEquals('HEAD_NULL_DELEGATE', 'NO_FAULT ' + copies.size());
    }
}
