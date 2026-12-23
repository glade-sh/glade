System.runAs(new User(Id = UserInfo.getUserId())) {
    for (Integer i = 0; i < 2; i++) {
        Flow.Interview f = Flow.Interview.createInterview('ReviewSequence', new Map<String,Object>());
        f.start();
    }
    System.assertEquals(2, [SELECT COUNT() FROM FlowOrchestrationInstance]);
}
