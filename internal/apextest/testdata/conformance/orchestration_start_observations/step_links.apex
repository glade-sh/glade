for (Integer i = 0; i < 2; i++) {
    Flow.Interview f = Flow.Interview.createInterview('ReviewSequence', new Map<String,Object>());
    f.start();
}
List<FlowOrchestrationStepInstance> steps = [
    SELECT OrchestrationInstanceId, StageInstanceId FROM FlowOrchestrationStepInstance
];
System.assertEquals(2, steps.size());
for (FlowOrchestrationStepInstance row : steps) {
    System.assertEquals(null, row.OrchestrationInstanceId);
    System.assertEquals(null, row.StageInstanceId);
}
