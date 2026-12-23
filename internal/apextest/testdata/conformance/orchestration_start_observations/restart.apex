Flow.Interview f = Flow.Interview.createInterview('ReviewSequence', new Map<String,Object>());
f.start();
f.start();
System.assertEquals(1, [SELECT COUNT() FROM FlowOrchestrationInstance]);
System.assertEquals(1, [SELECT COUNT() FROM FlowOrchestrationStageInstance]);
System.assertEquals(1, [SELECT COUNT() FROM FlowOrchestrationStepInstance]);
