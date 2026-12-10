HeapTimingProbe.configure('sampleNearHard', 102, 600000);
HeapTimingProbe.sampled();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
