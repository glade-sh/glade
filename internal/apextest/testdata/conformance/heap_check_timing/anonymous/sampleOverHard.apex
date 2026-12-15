HeapTimingProbe.configure('sampleOverHard', 102, 1500000);
HeapTimingProbe.sampled();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
