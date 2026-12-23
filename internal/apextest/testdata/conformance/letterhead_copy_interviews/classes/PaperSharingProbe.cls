@IsTest
private class PaperSharingProbe {
    @IsTest
    static void runPrivate() {
        PaperAction.variant = 'runPrivate';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperPrivateActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void runOpen() {
        PaperAction.variant = 'runOpen';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperOpenActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void runDerived() {
        PaperAction.variant = 'runDerived';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperDerivedActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
}
