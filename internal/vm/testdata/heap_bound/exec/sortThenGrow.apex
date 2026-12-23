List<String> l = new List<String>();
for (Integer i = 0; i < 30; i++) { l.add(HeapHolder.big(i)); }
l.sort();
for (Integer i = 0; i < 200; i++) { l.add(HeapHolder.big(1000 + i)); }
