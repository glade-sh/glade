Map<String, String> source = new Map<String, String>{ 'first' => 'x' };
Set<String> keys = source.keySet();
for (Integer i = 0; i < 100; i++) {
    source.put(HeapHolder.big(i), 'v' + i);
    if (Math.mod(i, 10) == 0) { source.remove('first'); source.put('first', 'y' + i); }
}
Integer total = keys.size();
