List<String> l = new List<String>();
Map<String, List<Account>> m = new Map<String, List<Account>>();
for (Integer i = 0; i < 300; i++) {
    l.add(HeapHolder.mid(i));
    String k = 'k' + Math.mod(i, 7);
    if (!m.containsKey(k)) { m.put(k, new List<Account>()); }
    m.get(k).add(new Account(Name = 'N' + i, Description = HeapHolder.mid(i)));
}
HeapHolder.cache.addAll(l);
System.assertEquals(-1, Limits.getHeapSize(), 'heap figure');
