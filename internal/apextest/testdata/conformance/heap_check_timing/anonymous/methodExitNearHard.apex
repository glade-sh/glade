HeapTimingProbe.configure('methodExitNearHard', 102, 600000);
List<String> result = HeapTimingProbe.returnHeap();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerLive=' + Limits.getHeapSize());
result.clear();
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|callerCleared=' + Limits.getHeapSize());
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
