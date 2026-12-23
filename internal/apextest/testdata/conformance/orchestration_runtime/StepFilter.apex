@IsTest
private class StepFilter {
    @IsTest static void probe() {
        for (Integer i = 0; i < 2; i++) {
            Flow.Interview f = Flow.Interview.createInterview('DelaySequence', new Map<String,Object>());
            f.start();
        }
        Integer missingBoth = [
            SELECT COUNT() FROM FlowOrchestrationStepInstance
            WHERE OrchestrationInstanceId = null AND StageInstanceId = null
        ];
        System.assertEquals(2, missingBoth);
    }
}
