@IsTest
private class PaperRowProbe {
    @IsTest
    static void twoRows() {
        PaperAction.variant = 'twoRows';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void manyRows() {
        PaperAction.variant = 'manyRows';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void mixedRows() {
        PaperAction.variant = 'mixedRows';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
}
