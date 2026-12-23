List<String> l = new List<String>();
for (Integer r = 0; r < 30; r++) { l.clear(); for (Integer i = 0; i < 10; i++) { l.add(HeapHolder.big(r * 100 + i)); } }
for (Integer i = 0; i < 200; i++) { l.add(HeapHolder.big(90000 + i)); }
