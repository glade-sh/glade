HeapTimingProbe.configure('dmlOverReported', 17, 1250000);
HeapTimingProbe.dmlWithHeap();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
