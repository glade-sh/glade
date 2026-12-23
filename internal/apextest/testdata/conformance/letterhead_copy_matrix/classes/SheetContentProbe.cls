@IsTest
private class SheetContentProbe {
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
    static void explicitNull() {
        SObject item = deep();
        item.put('LetterheadHeader', null);
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            saveRows(new List<SObject>{ item }));
    }
    @IsTest
    static void nullAgain() {
        SObject item = deep();
        item.put('LetterheadFooter', 'Note');
        item.put('LetterheadFooter', null);
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            saveRows(new List<SObject>{ item }));
    }
    @IsTest
    static void noPriorFields() {
        System.assertEquals('System.UnexpectedException: Salesforce System Error (-1845616714)',
            saveRows(new List<SObject>{ resetRow(fresh()).clone(false, true, false, false) }));
    }
    @IsTest
    static void serviceNull() {
        SObject item = cleared();
        item.put('LetterheadFooter', null);
        System.assertEquals('System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null',
            'CLONED ' + SheetCopyService.duplicate(new List<SObject>{ item }).size());
    }
    @IsTest
    static void serviceUnwritten() {
        System.assertEquals('System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null',
            'CLONED ' + SheetCopyService.duplicate(new List<SObject>{ resetRow(fresh()) }).size());
    }
}
