HeapTimingProbe.configure('dmlNearHard', 102, 600000);
HeapTimingProbe.dmlWithHeap();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
