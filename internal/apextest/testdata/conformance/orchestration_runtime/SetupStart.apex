@IsTest
private class SetupStart {
    @TestSetup static void prepare() {
        for (Integer i = 0; i < 2; i++) {
            Flow.Interview f = Flow.Interview.createInterview('DelaySequence', new Map<String,Object>());
            f.start();
        }
    }
    @IsTest static void probe() {
        List<FlowOrchestrationStepInstance> steps = [
            SELECT OrchestrationInstanceId, StageInstanceId FROM FlowOrchestrationStepInstance
        ];
        System.assertEquals(2, steps.size());
        for (FlowOrchestrationStepInstance step : steps) {
            System.assertEquals(null, step.OrchestrationInstanceId);
            System.assertEquals(null, step.StageInstanceId);
        }
    }
}
