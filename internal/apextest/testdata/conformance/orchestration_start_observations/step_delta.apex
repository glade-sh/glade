Integer initialCount = [SELECT COUNT() FROM FlowOrchestrationStepInstance];
for (Integer i = 0; i < 2; i++) {
    Flow.Interview f = Flow.Interview.createInterview('ReviewSequence', new Map<String,Object>());
    f.start();
}
Integer value = [SELECT COUNT() FROM FlowOrchestrationStepInstance] - initialCount;
System.debug('OBS ' + value);
