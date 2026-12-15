HeapTimingProbe.configure('describeSmall', 10, 0);
System.assertEquals(10, HeapTimingDescribe.first.size());
System.assertEquals(10, HeapTimingDescribe.second.size());
String key = new List<String>(HeapTimingDescribe.first.keySet())[0];
System.assertEquals(HeapTimingDescribe.first.get(key).getName(), HeapTimingDescribe.second.get(key).getName());
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|read=' + Limits.getHeapSize());
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
