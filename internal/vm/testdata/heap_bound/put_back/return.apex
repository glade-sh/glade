HeapPutBack.fill(40);
List<String> held = HeapPutBack.rows;
HeapPutBack.clearGiven(held);
held.add(HeapHolder.big(8));
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
