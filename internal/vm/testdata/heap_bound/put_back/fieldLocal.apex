HeapPutBack.fill(40);
HeapPutBack held = HeapPutBack.one;
held.items.add(held.clearItems());
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
