@IsTest
private class PaperFormProbe {
    @IsTest
    static void typedRows() {
        PaperAction.variant = 'typedRows';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void defaultFlags() {
        PaperAction.variant = 'defaultFlags';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void preserveAll() {
        PaperAction.variant = 'preserveAll';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
    @IsTest
    static void clearShallow() {
        PaperAction.variant = 'clearShallow';
        String outcome = 'SUCCESS';
        try {
            Flow.Interview.createInterview('PaperActionFlow', new Map<String, Object>()).start();
        } catch (Exception err) {
            outcome = err.getTypeName() + ': ' + err.getMessage();
        }
        System.assertEquals('System.FlowException: An Apex error occurred: System.UnexpectedException: Cannot invoke "common.apex.spi.RowProvider.getKeys(java.util.Set)" because "this.delegate" is null', outcome);
    }
}
