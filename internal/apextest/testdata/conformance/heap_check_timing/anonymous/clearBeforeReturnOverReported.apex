HeapTimingProbe.configure('clearBeforeReturnOverReported', 17, 1250000);
List<String> result = HeapTimingProbe.returnAfterClear();
System.assertEquals(0, result.size());
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
