List<List<String>> all = new List<List<String>>();
for (Integer i = 0; i < 60; i++) {
    List<String> part = HeapHolder.fresh(4, i);
    all.add(part);
    HeapHolder.grow(part, i);
    HeapHolder h = new HeapHolder();
    h.items = part;
    h.push(HeapHolder.mid(i));
    HeapHolder.registry.put(i, h);
}
