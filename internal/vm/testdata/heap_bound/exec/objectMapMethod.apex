HeapHolder h = new HeapHolder();
for (Integer i = 0; i < 200; i++) { h.keep('k' + i, HeapHolder.big(i)); }
