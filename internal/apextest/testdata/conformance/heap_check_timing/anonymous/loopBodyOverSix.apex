HeapTimingProbe.configure('loopBodyOverSix', 9, 1250000);
HeapTimingProbe.loopImmediate();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
