Map<String, String> m = new Map<String, String>();
Set<String> keys = m.keySet();
for (Integer i = 0; i < 80; i++) { m.put(HeapHolder.big(i), 'v'); }
System.assertEquals(80, keys.size());
