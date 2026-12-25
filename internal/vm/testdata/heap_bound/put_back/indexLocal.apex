HeapPutBack.fill(40);
List<String> held = HeapPutBack.rows;
held[0] = HeapPutBack.keepOneRow();
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
