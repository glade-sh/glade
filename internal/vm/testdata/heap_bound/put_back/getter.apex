HeapPutBack.fill(40);
HeapPutBack.cleared.add(HeapHolder.big(10));
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
