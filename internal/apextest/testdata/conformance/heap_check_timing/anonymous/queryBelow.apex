HeapTimingProbe.configure('queryBelow', 9, 500000);
HeapTimingProbe.queryWithHeap();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
