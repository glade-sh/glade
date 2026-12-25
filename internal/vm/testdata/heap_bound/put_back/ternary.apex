HeapPutBack.fill(40);
List<String> held = HeapPutBack.rows;
held = HeapPutBack.clearRows() == null ? held : HeapPutBack.rows;
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
