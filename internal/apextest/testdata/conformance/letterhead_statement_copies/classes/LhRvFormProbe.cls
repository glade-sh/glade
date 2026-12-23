@IsTest
private class LhRvFormProbe {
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
    static EnhancedLetterhead typedCleared() {
        EnhancedLetterhead item = (EnhancedLetterhead) loaded('Original sheet');
        item.LetterheadHeader = 'Sample header';
        item.clear();
        item.Name = 'Reused sheet';
        return item;
    }
    static String partial(SObject item) {
        Database.SaveResult result = Database.insert(item, false);
        return result.isSuccess() ? 'SUCCESS' : String.valueOf(result.getErrors()[0].getStatusCode());
    }
    // HEAD: uncatchable System.UnexpectedException (null delegate) before the assertion.
    @IsTest
    static void typedListDeepClone() {
        List<EnhancedLetterhead> copies = new List<EnhancedLetterhead>{ typedCleared() }.deepClone(false, false, false);
        System.assertEquals('HEAD_NULL_DELEGATE', 'NO_FAULT ' + copies.size());
    }
    // HEAD: uncatchable System.UnexpectedException (null delegate) before the assertion.
    @IsTest
    static void noArgListDeepClone() {
        List<SObject> copies = new List<SObject>{ cleared() }.deepClone();
        System.assertEquals('HEAD_NULL_DELEGATE', 'NO_FAULT ' + copies.size());
    }
    // HEAD: uncatchable System.UnexpectedException (null delegate) before the assertion.
    @IsTest
    static void preserveAllListDeepClone() {
        List<SObject> copies = new List<SObject>{ cleared() }.deepClone(true, true, true);
        System.assertEquals('HEAD_NULL_DELEGATE', 'NO_FAULT ' + copies.size());
    }
    // HEAD: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void twoArgDeepCopy() {
        System.assertEquals('HEAD_M1845616714', partial(cleared().clone(false, true)));
    }
    // HEAD: uncatchable System.UnexpectedException (-1845616714) before the assertion.
    @IsTest
    static void typedDeepCopy() {
        System.assertEquals('HEAD_M1845616714', partial(typedCleared().clone(false, true, false, false)));
    }
    // HEAD: uncatchable System.UnexpectedException (-1187295299) before the assertion.
    @IsTest
    static void typedCopy() {
        System.assertEquals('HEAD_M1187295299', partial(typedCleared().clone(false, false, false, false)));
    }
}
