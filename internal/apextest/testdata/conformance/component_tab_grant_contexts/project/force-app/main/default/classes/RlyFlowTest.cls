@IsTest private class RlyFlowTest {
    @IsTest static void probe() {
        Flow.Interview f = Flow.Interview.createInterview('RlyFlow', new Map<String, Object>());
        f.start();
        System.assertEquals('rly=0 other=1', RlyAction.last, 'OBS flowAction');
    }
}
