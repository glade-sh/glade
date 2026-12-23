List<HeapHolder> kept = new List<HeapHolder>();
Integer largest = 0;
for (Integer i = 0; i < 60; i++) {
  for (Integer k = 0; k < 6; k++) { kept.add(new HeapHolder(HeapHolder.big(k))); HeapHolder.registry.put(k, kept[k]); }
  if (Math.mod(i, 4) == 0) { largest = Math.max(largest, Limits.getHeapSize()); }
}
Integer done = kept.size();
