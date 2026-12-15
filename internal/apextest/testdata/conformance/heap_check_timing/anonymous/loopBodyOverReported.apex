HeapTimingProbe.configure('loopBodyOverReported', 17, 1250000);
HeapTimingProbe.loopImmediate();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
