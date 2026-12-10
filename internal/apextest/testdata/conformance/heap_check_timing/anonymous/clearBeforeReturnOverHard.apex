HeapTimingProbe.configure('clearBeforeReturnOverHard', 102, 1500000);
List<String> result = HeapTimingProbe.returnAfterClear();
System.assertEquals(0, result.size());
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
