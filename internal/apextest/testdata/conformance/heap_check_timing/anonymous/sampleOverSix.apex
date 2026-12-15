HeapTimingProbe.configure('sampleOverSix', 9, 1250000);
HeapTimingProbe.sampled();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
