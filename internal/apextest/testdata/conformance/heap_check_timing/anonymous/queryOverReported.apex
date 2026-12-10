HeapTimingProbe.configure('queryOverReported', 17, 1250000);
HeapTimingProbe.queryWithHeap();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
