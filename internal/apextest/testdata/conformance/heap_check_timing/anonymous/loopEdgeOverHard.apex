HeapTimingProbe.configure('loopEdgeOverHard', 102, 1500000);
HeapTimingProbe.loopEdge();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
