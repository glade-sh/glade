HeapTimingProbe.configure('loopBodyOverHard', 102, 1500000);
HeapTimingProbe.loopImmediate();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
