@IsTest
private class SetupStageLink {
    @TestSetup static void prepare() {
        for (Integer i = 0; i < 2; i++) {
            Flow.Interview f = Flow.Interview.createInterview('DelaySequence', new Map<String,Object>());
            f.start();
        }
    }
    @IsTest static void probe() {
        List<FlowOrchestrationStepInstance> steps = [
            SELECT StageInstanceId FROM FlowOrchestrationStepInstance
        ];
        Integer missingStage = 0;
        for (FlowOrchestrationStepInstance step : steps) {
            if (step.StageInstanceId == null) {
                missingStage++;
            }
        }
        System.assertEquals('steps 2 stageNull 2', 'steps ' + steps.size() + ' stageNull ' + missingStage);
    }
}
