HeapTimingProbe.configure('dmlOverHard', 102, 1500000);
HeapTimingProbe.dmlWithHeap();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
