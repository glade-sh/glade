List<String> base = HeapHolder.fresh(5, 1);
List<List<String>> keep = new List<List<String>>();
for (Integer i = 0; i < 60; i++) { List<String> c = base.clone(); c.add(HeapHolder.big(5000 + i)); keep.add(c); }
