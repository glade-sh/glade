HeapTimingProbe.configure('loopEdgeOverReported', 17, 1250000);
HeapTimingProbe.loopEdge();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
