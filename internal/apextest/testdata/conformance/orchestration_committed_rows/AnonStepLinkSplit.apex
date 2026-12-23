Integer stepInstanceBefore = [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE OrchestrationInstanceId != null];
Integer stepStageBefore = [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE StageInstanceId != null];
Integer stageInstanceBefore = [SELECT COUNT() FROM FlowOrchestrationStageInstance WHERE OrchestrationInstanceId != null];
for (Integer i = 0; i < 2; i++) {
    Flow.Interview.createInterview('DelaySequence', new Map<String,Object>()).start();
}
Integer stepInstance = [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE OrchestrationInstanceId != null] - stepInstanceBefore;
Integer stepStage = [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE StageInstanceId != null] - stepStageBefore;
Integer stageInstance = [SELECT COUNT() FROM FlowOrchestrationStageInstance WHERE OrchestrationInstanceId != null] - stageInstanceBefore;
System.debug('OBS stepInstance=' + stepInstance + ' stepStage=' + stepStage + ' stageInstance=' + stageInstance);
