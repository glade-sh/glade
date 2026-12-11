HeapTimingProbe.configure('dmlBelow', 9, 500000);
HeapTimingProbe.dmlWithHeap();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
