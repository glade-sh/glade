HeapTimingProbe.configure('loopEdgeNearHard', 102, 600000);
HeapTimingProbe.loopEdge();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
