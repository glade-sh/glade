HeapTimingProbe.configure('loopEdgeBelow', 9, 500000);
HeapTimingProbe.loopEdge();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
