HeapTimingProbe.configure('transactionExitOverReported', 17, 1250000);
List<String> values = new List<String>();
String chunk = 'x'.repeat(500000);
for (Integer i = 0; i < HeapTimingProbe.items; i++) {
    values.add(chunk + i);
}
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|before=' + Limits.getHeapSize());
values.add('y'.repeat(HeapTimingProbe.growth));
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|live=' + Limits.getHeapSize());
HeapTimingProbe.retained = values;
System.debug(LoggingLevel.ERROR, 'HT|' + HeapTimingProbe.caseId + '|done=' + 1);
