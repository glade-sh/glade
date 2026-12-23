Map<Integer, List<String>> m = new Map<Integer, List<String>>();
for (Integer i = 0; i < 10; i++) { m.put(i, new List<String>()); }
Integer n = 0;
for (Integer r = 0; r < 30; r++) { for (List<String> v : m.values()) { v.add(HeapHolder.big(n)); n++; } }
