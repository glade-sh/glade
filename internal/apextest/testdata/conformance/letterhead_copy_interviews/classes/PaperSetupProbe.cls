@IsTest
private class PaperSetupProbe {
    @TestSetup
    static void duringSetup() {
        PaperAction.variant = 'duringSetup';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest static void verifySetup() { System.assertEquals(true, Test.isRunningTest()); }
}
