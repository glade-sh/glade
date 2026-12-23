List<String> l = new List<String>{ '' , '' };
for (Integer i = 0; i < 200; i++) { l[Math.mod(i, 2)] += HeapHolder.big(i); }
