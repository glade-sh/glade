Map<String, List<String>> groups = new Map<String, List<String>>();
for (Integer i = 0; i < 600; i++) {
    String k = 'g' + Math.mod(i, 7);
    if (!groups.containsKey(k)) { groups.put(k, new List<String>()); }
    groups.get(k).add(HeapHolder.mid(i));
    List<String> same = groups.get(k);
    same.add('t' + i);
}
Map<String, List<String>> copy = groups.clone();
for (String k : copy.keySet()) { copy.get(k).add(HeapHolder.big(1)); }
