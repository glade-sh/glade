HeapTimingProbe.configure('staticInitBelow', 9, 500000);
System.assertEquals(0, HeapTimingStatic.remaining);
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
