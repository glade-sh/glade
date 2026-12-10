HeapTimingProbe.configure('loopBodyBelow', 9, 500000);
HeapTimingProbe.loopImmediate();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
