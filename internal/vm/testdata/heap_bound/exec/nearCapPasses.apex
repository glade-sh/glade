List<String> l = new List<String>();
for (Integer i = 0; i < 55; i++) { l.add(HeapHolder.big(i)); }
Integer n = 0;
for (Integer i = 0; i < 2000; i++) { n += l[Math.mod(i, 55)].length(); }
System.assert(n > 0);
