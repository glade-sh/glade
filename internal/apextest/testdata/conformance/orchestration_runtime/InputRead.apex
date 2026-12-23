@IsTest
private class InputRead {
    @IsTest static void probe() {
        Map<String,Object> inputs = new Map<String,Object>{'caption' => 'sample'};
        Flow.Interview f = Flow.Interview.createInterview('CaptionSequence', inputs);
        f.start();
        System.assertEquals(null, f.getVariableValue('caption'));
    }
}
