HeapTimingProbe.configure('methodOverSix', 9, 1250000);
HeapTimingProbe.immediate();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
