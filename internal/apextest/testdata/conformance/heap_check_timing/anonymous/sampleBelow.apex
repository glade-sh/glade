HeapTimingProbe.configure('sampleBelow', 9, 500000);
HeapTimingProbe.sampled();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
