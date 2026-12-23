@IsTest
private class SheetSetupProbe {
    @TestSetup
    static void prepare() {
        SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
        item.put('Name', 'Initial sheet');
        item.put('LetterheadHeader', 'Title');
        item.clear();
        item.put('Name', 'After clear');
        System.assertEquals('System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null',
            'CLONED ' + SheetCopyService.duplicate(new List<SObject>{ item }).size());
    }
    @IsTest
    static void setupCopy() {
        System.assertEquals(true, Test.isRunningTest());
    }
}
