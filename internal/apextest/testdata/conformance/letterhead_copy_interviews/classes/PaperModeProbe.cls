@IsTest
private class PaperModeProbe {
    @IsTest
    static void runSystemModeWithSharing() {
        PaperAction.variant = 'runSystemModeWithSharing';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperSystemModeWithSharingFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void runSystemModeWithoutSharing() {
        PaperAction.variant = 'runSystemModeWithoutSharing';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperSystemModeWithoutSharingFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void runUserMode() {
        PaperAction.variant = 'runUserMode';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperUserModeFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
}
