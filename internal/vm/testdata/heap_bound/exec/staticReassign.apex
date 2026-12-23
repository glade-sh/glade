for (Integer i = 0; i < 60; i++) { HeapHolder.cache = HeapHolder.fresh(3, i); }
for (Integer i = 0; i < 60; i++) { List<String> more = HeapHolder.fresh(3, 1000 + i); HeapHolder.cache.addAll(more); }
