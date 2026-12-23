@IsTest
private class RepeatStart {
    @IsTest static void probe() {
        Flow.Interview f = Flow.Interview.createInterview('DelaySequence', new Map<String,Object>());
        f.start();
        String outcome = 'returned';
        try {
            f.start();
        } catch (TypeException e) {
            outcome = e.getMessage();
        }
        System.assertEquals('Invalid type: DelaySequence', outcome);
        System.assertEquals(1, [SELECT COUNT() FROM FlowOrchestrationInstance]);
    }
}
