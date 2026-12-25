HeapPutBack.fill(40);
List<String> held = HeapPutBack.rows;
for (Integer i = 0; i < held.size(); i++) { HeapPutBack.clearRows(); }
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
