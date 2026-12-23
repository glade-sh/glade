Map<String, Integer> byType = new Map<String, Integer>();
for (AggregateResult r : [SELECT Type t, COUNT(Id) n FROM Group GROUP BY Type ORDER BY Type]) {
    byType.put(String.valueOf(r.get('t')), (Integer) r.get('n'));
}
System.debug('OBS ' + [SELECT COUNT() FROM Group] + '|' + JSON.serialize(byType));
