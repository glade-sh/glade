for (Integer i = 0; i < 2; i++) {
    Flow.Interview f = Flow.Interview.createInterview('QuickSequence', new Map<String,Object>());
    f.start();
}
System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationInstance]);
System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationStageInstance]);
System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationStepInstance]);
