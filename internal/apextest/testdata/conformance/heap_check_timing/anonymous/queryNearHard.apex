HeapTimingProbe.configure('queryNearHard', 102, 600000);
HeapTimingProbe.queryWithHeap();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
