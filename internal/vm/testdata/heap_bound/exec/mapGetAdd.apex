Map<Integer, List<String>> m = new Map<Integer, List<String>>();
for (Integer i = 0; i < 300; i++) {
    Integer k = Math.mod(i, 5);
    if (!m.containsKey(k)) { m.put(k, new List<String>()); }
    m.get(k).add(HeapHolder.big(i));
}
