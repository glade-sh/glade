@IsTest
private class RepeatResidue {
    @IsTest static void probe() {
        Flow.Interview f = Flow.Interview.createInterview('DelaySequence', new Map<String,Object>());
        f.start();
        String outcome = 'returned';
        try {
            f.start();
        } catch (FlowException e) {
            outcome = e.getMessage();
        }
        String counts = outcome
            + ' instances ' + [SELECT COUNT() FROM FlowOrchestrationInstance]
            + ' stages ' + [SELECT COUNT() FROM FlowOrchestrationStageInstance]
            + ' steps ' + [SELECT COUNT() FROM FlowOrchestrationStepInstance];
        System.assertEquals('Interview already started. instances 1 stages 1 steps 1', counts);
    }
}
