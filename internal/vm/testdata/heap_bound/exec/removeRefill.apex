List<String> l = new List<String>();
for (Integer i = 0; i < 2000; i++) { l.add(HeapHolder.big(i)); if (Math.mod(i, 3) != 0) { l.remove(0); } }
