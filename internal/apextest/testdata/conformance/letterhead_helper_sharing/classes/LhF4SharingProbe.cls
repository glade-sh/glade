@IsTest
private class LhF4SharingProbe {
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
    static void plainHelper() {
        System.assertEquals('SUCCESS', partial(LhF4PlainHelper.deepCopies(new List<SObject>{ cleared() })[0]));
    }
    @IsTest
    static void withSharingHelper() {
        System.assertEquals('SUCCESS', partial(LhF4WithSharingHelper.deepCopies(new List<SObject>{ cleared() })[0]));
    }
    @IsTest
    static void withoutSharingHelper() {
        System.assertEquals('SUCCESS', partial(LhF4WithoutSharingHelper.deepCopies(new List<SObject>{ cleared() })[0]));
    }
    @IsTest
    static void inheritedSharingHelper() {
        System.assertEquals('SUCCESS', partial(LhF4InheritedSharingHelper.deepCopies(new List<SObject>{ cleared() })[0]));
    }
    @IsTest
    static void populatedControl() {
        System.assertEquals('SUCCESS', partial(LhF4WithSharingHelper.deepCopies(new List<SObject>{ populated() })[0]));
    }
}
