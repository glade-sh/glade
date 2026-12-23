@IsTest
private class StepLinkSplit {
    @IsTest static void probe() {
        for (Integer i = 0; i < 2; i++) {
            Flow.Interview f = Flow.Interview.createInterview('DelaySequence', new Map<String,Object>());
            f.start();
        }
        Integer linkedToInstance = [
            SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE OrchestrationInstanceId != null
        ];
        Integer missingStage = [
            SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE StageInstanceId = null
        ];
        System.assertEquals('instance 2 stageNull 2', 'instance ' + linkedToInstance + ' stageNull ' + missingStage);
    }
}
