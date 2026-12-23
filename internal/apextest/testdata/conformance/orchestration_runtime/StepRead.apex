@IsTest
private class StepRead {
    @IsTest static void probe() {
        for (Integer i = 0; i < 2; i++) {
            Flow.Interview f = Flow.Interview.createInterview('DelaySequence', new Map<String,Object>());
            f.start();
        }
        String outcome;
        try {
            List<FlowOrchestrationStepInstance> steps = [
                SELECT Id FROM FlowOrchestrationStepInstance
            ];
            outcome = 'rows ' + steps.size();
        } catch (TypeException e) {
            outcome = e.getMessage();
        }
        System.assertEquals('Invalid type: DelaySequence', outcome);
    }
}
