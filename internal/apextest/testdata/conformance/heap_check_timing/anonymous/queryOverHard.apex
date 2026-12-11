HeapTimingProbe.configure('queryOverHard', 102, 1500000);
HeapTimingProbe.queryWithHeap();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
