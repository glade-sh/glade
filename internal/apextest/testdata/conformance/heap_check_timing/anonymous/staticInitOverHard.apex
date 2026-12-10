HeapTimingProbe.configure('staticInitOverHard', 102, 1500000);
System.assertEquals(0, HeapTimingStatic.remaining);
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
