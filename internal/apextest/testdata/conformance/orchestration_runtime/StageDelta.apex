Integer beforeCount = [SELECT COUNT() FROM FlowOrchestrationStageInstance];
for (Integer i = 0; i < 2; i++) {
    Flow.Interview f = Flow.Interview.createInterview('DelaySequence', new Map<String,Object>());
    f.start();
}
Integer value = [SELECT COUNT() FROM FlowOrchestrationStageInstance] - beforeCount;
System.debug('OBS ' + value);
