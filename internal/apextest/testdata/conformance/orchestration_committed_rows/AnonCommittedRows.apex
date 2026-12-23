String before;
try {
    Set<Id> instances = new Map<Id, FlowOrchestrationInstance>([SELECT Id FROM FlowOrchestrationInstance]).keySet();
    before = 'instances=' + instances.size()
        + ' stages=' + [SELECT COUNT() FROM FlowOrchestrationStageInstance]
        + ' stagesLive=' + [SELECT COUNT() FROM FlowOrchestrationStageInstance WHERE OrchestrationInstanceId IN :instances]
        + ' steps=' + [SELECT COUNT() FROM FlowOrchestrationStepInstance];
} catch (Exception e) {
    before = e.getTypeName() + ': ' + e.getMessage();
}
for (Integer i = 0; i < 2; i++) {
    Flow.Interview.createInterview('DelaySequence', new Map<String,Object>()).start();
}
System.debug('OBS before ' + before);
