HeapPutBack.fill(40);
List<String> held = HeapPutBack.rows;
try { HeapPutBack.clearGivenAndFail(held); } catch (HeapErrException e) { held.add(HeapHolder.big(9)); }
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
