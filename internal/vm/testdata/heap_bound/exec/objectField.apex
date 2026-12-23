List<HeapHolder> hs = new List<HeapHolder>();
for (Integer i = 0; i < 200; i++) { HeapHolder h = new HeapHolder(); hs.add(h); h.text = HeapHolder.big(i); }
