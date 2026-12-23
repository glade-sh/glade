Integer stagesBefore = [SELECT COUNT() FROM FlowOrchestrationStageInstance WHERE OrchestrationInstanceId = null];
Integer stepsBefore = [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE OrchestrationInstanceId = null AND StageInstanceId = null];
Flow.Interview first;
for (Integer i = 0; i < 2; i++) {
    Flow.Interview f = Flow.Interview.createInterview('DelaySequence', new Map<String,Object>());
    f.start();
    first = (first == null) ? f : first;
}
String stageRows;
try {
    List<FlowOrchestrationStageInstance> rows = [SELECT Id, OrchestrationInstanceId FROM FlowOrchestrationStageInstance];
    stageRows = String.valueOf(rows.size());
} catch (Exception e) {
    stageRows = e.getTypeName() + ': ' + e.getMessage();
}
Integer stagesUnlinked = [SELECT COUNT() FROM FlowOrchestrationStageInstance WHERE OrchestrationInstanceId = null] - stagesBefore;
Integer stepsUnlinked = [SELECT COUNT() FROM FlowOrchestrationStepInstance WHERE OrchestrationInstanceId = null AND StageInstanceId = null] - stepsBefore;
String repeat = 'returned';
try {
    first.start();
} catch (Exception e) {
    repeat = e.getTypeName() + ': ' + e.getMessage();
}
System.debug('OBS stageRows=' + stageRows + ' stagesUnlinked=' + stagesUnlinked + ' stepsUnlinked=' + stepsUnlinked + ' repeat=' + repeat);
