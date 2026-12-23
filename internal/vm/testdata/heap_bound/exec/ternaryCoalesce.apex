Map<Integer, String> m = new Map<Integer, String>();
for (Integer i = 0; i < 200; i++) { String v = Math.mod(i, 2) == 0 ? HeapHolder.big(i) : null; m.put(i, v ?? HeapHolder.big(i + 5000)); }
