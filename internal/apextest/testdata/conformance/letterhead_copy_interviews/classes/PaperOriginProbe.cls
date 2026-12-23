@IsTest
private class PaperOriginProbe {
    @IsTest
    static void fromBlock() {
        System.runAs(new User(Id = UserInfo.getUserId())) {
            SObject item = Schema.getGlobalDescribe().get('EnhancedLetterhead').newSObject(null, true);
            item.put('Name', 'Start');
            item.put('LetterheadHeader', 'Banner');
            item.clear();
            item.put('Name', 'After clear');
            PaperOriginAction.prepared = item;
        }
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperOriginActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
}
