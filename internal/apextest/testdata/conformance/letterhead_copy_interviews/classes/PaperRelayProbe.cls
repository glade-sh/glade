@IsTest
private class PaperRelayProbe {
    @IsTest
    static void oneHelper() {
        PaperAction.variant = 'oneHelper';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void twoHelpers() {
        PaperAction.variant = 'twoHelpers';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
}
