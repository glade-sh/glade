for (Integer round = 0; round < 5; round++) {
    for (Integer i = 0; i < 30; i++) { HeapHolder.cache.add(HeapHolder.big(i)); HeapHolder.registry.put(i, new HeapHolder(HeapHolder.mid(i))); }
    HeapHolder.cache = new List<String>();
    HeapHolder.registry = new Map<Integer, HeapHolder>();
}
for (Integer i = 0; i < 400; i++) { HeapHolder.cache.add(HeapHolder.big(i)); HeapHolder.bigText = HeapHolder.big(i); }
