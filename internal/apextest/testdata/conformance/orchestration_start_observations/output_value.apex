Map<String,Object> inputs = new Map<String,Object>{'caption' => 'sample'};
Flow.Interview f = Flow.Interview.createInterview('LabeledSequence', inputs);
f.start();
System.assertEquals(null, f.getVariableValue('caption'));
