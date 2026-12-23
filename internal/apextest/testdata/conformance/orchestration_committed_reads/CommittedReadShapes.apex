Set<Id> ids = new Map<Id, FlowOrchestrationInstance>([SELECT Id FROM FlowOrchestrationInstance]).keySet();
Integer stages = [SELECT COUNT() FROM FlowOrchestrationStageInstance];
Integer instCount = [SELECT COUNT() FROM FlowOrchestrationInstance];
Integer instStatus = [SELECT Id, Status FROM FlowOrchestrationInstance].size();
Integer instDyn = Database.query('SELECT Id FROM FlowOrchestrationInstance').size();
Integer stepCount = [SELECT COUNT() FROM FlowOrchestrationStepInstance];
Integer stepId = [SELECT Id FROM FlowOrchestrationStepInstance].size();
Integer stepDyn = Database.countQuery('SELECT COUNT() FROM FlowOrchestrationStepInstance');
Integer stepLinked = [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE OrchestrationInstanceId IN :ids];
String obs = 'residue=' + (stages > 0)
    + ' instId=' + (ids.size() == stages ? 'eq' : 'ne')
    + ' instCount=' + (instCount == stages ? 'eq' : 'ne')
    + ' instStatus=' + (instStatus == stages ? 'eq' : 'ne')
    + ' instDyn=' + (instDyn == stages ? 'eq' : 'ne')
    + ' stepCount=' + (stepCount == stages ? 'eq' : 'ne')
    + ' stepId=' + (stepId == stages ? 'eq' : 'ne')
    + ' stepDyn=' + (stepDyn == stages ? 'eq' : 'ne')
    + ' stepLinked=' + (stepLinked == stages ? 'eq' : 'ne');
for (Integer i = 0; i < 2; i++) {
    Flow.Interview.createInterview('DelaySequence', new Map<String,Object>()).start();
}
System.debug('OBS ' + obs);
