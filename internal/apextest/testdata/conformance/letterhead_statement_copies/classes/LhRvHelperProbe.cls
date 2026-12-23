@IsTest
private class LhRvHelperProbe {
    static SObject populated() {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        item.put('Name', 'Original sheet');
        item.put('LetterheadHeader', 'Sample header');
        return item;
    }
    static SObject cleared() {
        SObject item = populated();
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
    static void testUtilDeepClone() {
        List<SObject> copies = LhRvHelperTestUtil.deepCopies(new List<SObject>{ cleared() });
        System.assertEquals('HEAD_NULL_DELEGATE', 'NO_FAULT ' + copies.size());
    }
    @IsTest
    static void plainDeepClone() {
        System.assertEquals('SUCCESS', partial(LhRvHelperPlain.deepCopies(new List<SObject>{ cleared() })[0]));
    }
    // HEAD: uncatchable System.UnexpectedException (-1187295299) before the assertion.
    @IsTest
    static void plainCopy() {
        System.assertEquals('HEAD_M1187295299', partial(LhRvHelperPlain.copy(cleared())));
    }
    // HEAD: uncatchable Internal Salesforce Error (1133912313) before the assertion.
    @IsTest
    static void plainClear() {
        System.assertEquals('HEAD_1133912313', partial(LhRvHelperPlain.emptied(populated())));
    }
}
