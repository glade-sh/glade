HeapTimingProbe.configure('methodOverHard', 102, 1500000);
HeapTimingProbe.immediate();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
