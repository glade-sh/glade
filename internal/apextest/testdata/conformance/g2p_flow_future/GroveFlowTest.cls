@IsTest private class GroveFlowTestVERSION {
    private static void submit(Boolean reject) {
        GroveFlowWorkVERSION.rejectCallback = reject;
        Flow.Interview.createInterview('GroveSubmitVERSION', new Map<String,Object>()).start();
        System.assertEquals(1, Limits.getFutureCalls(), 'flow must submit exactly one future');
    }
    @IsTest static void acceptWork() { submit(false); System.debug('GroveFlowSubmittedVERSION'); }
    @IsTest static void rejectWork() { submit(true); }
}
