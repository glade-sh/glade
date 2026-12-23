@IsTest
private class SheetFormProbe {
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
    static void twoFlags() {
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            saveRows(new List<SObject>{ cleared().clone(false, true) }));
    }
    @IsTest
    static void allFlags() {
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            saveRows(new List<SObject>{ cleared().clone(true, true, true, true) }));
    }
    @IsTest
    static void typedInsert() {
        EnhancedLetterhead item = (EnhancedLetterhead) filled();
        item.clear();
        item.Name = 'Updated';
        insert new List<EnhancedLetterhead>{ item.clone(false, true, false, false) };
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            'SUCCESS');
    }
    @IsTest
    static void defaultClone() {
        System.assertEquals('System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null',
            'CLONED ' + SheetCopyService.defaults(new List<SObject>{ cleared() }).size());
    }
    @IsTest
    static void typedClone() {
        EnhancedLetterhead item = (EnhancedLetterhead) filled();
        item.clear();
        item.Name = 'Revised';
        System.assertEquals('System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null',
            'CLONED ' + SheetCopyService.typed(new List<EnhancedLetterhead>{ item }).size());
    }
    @IsTest
    static void clearedShallow() {
        System.assertEquals('System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null',
            'CLONED ' + SheetCopyService.duplicate(new List<SObject>{ resetRow(filled().clone(false, false, false, false)) }).size());
    }
}
