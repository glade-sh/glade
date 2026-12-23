@IsTest
private class SheetFlowProbe {
    @IsTest
    static void flowCopy() {
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('SheetAutomation', new Map<String, Object>()).start();
        } catch (Exception ex) {
            outcome = ex.getTypeName() + ': ' + ex.getMessage();
        }
        System.assertEquals('RuntimeError: dml: flow action CopySheet failed: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
}
