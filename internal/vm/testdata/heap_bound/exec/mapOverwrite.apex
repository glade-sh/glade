Map<Integer, String> m = new Map<Integer, String>();
for (Integer i = 0; i < 400; i++) { m.put(Math.mod(i, 3), HeapHolder.big(i)); }
for (Integer i = 0; i < 200; i++) { m.put(i, HeapHolder.big(i)); }
