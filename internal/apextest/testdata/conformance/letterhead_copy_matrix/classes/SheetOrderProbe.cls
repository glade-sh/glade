@IsTest
private class SheetOrderProbe {
    static SObject fresh() {
        return Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
    }
    static SObject filled() {
        SObject item = fresh();
        item.put('Name', 'Initial sheet');
        item.put('LetterheadHeader', 'Banner');
        return item;
    }
    static SObject resetRow(SObject item) {
        item.clear();
        item.put('Name', 'Revised sheet');
        return item;
    }
    static SObject cleared() {
        return resetRow(filled());
    }
    static SObject deep() {
        return cleared().clone(false, true, false, false);
    }
    static SObject shallow() {
        return cleared().clone(false, false, false, false);
    }
    static String saveRows(List<SObject> items) {
        insert items;
        return 'SUCCESS';
    }
    @IsTest
    static void twoDeep() {
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            saveRows(new List<SObject>{ deep(), deep() }));
    }
    @IsTest
    static void twoBeforeCopy() {
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1187295299)',
            saveRows(new List<SObject>{ cleared(), cleared(), shallow() }));
    }
    @IsTest
    static void firstDeep() {
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            saveRows(new List<SObject>{ cleared(), deep(), shallow() }));
    }
    @IsTest
    static void populatedBetween() {
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            saveRows(new List<SObject>{ cleared(), filled(), deep() }));
    }
    @IsTest
    static void otherTypeBetween() {
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1187295299)',
            saveRows(new List<SObject>{ cleared(), new Account(Name = 'Paper'), shallow() }));
    }
    @IsTest
    static void longerList() {
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            saveRows(new List<SObject>{ filled(), cleared(), cleared(), deep(), shallow() }));
    }
    @IsTest
    static void mixedList() {
        System.assertEquals('System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null',
            'CLONED ' + SheetCopyService.duplicate(new List<SObject>{ new Account(Name = 'Paper'), cleared() }).size());
    }
    @IsTest
    static void manyItems() {
        System.assertEquals('System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null',
            'CLONED ' + SheetCopyService.duplicate(new List<SObject>{ filled(), filled(), filled(), cleared() }).size());
    }
}
