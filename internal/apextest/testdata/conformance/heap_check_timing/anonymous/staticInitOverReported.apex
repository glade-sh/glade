HeapTimingProbe.configure('staticInitOverReported', 17, 1250000);
System.assertEquals(0, HeapTimingStatic.remaining);
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
