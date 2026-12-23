Map<String, String> m = new Map<String, String>();
for (Integer i = 0; i < 50; i++) {
    Map<String, String> part = new Map<String, String>();
    for (Integer j = 0; j < 7; j++) { part.put('k' + i + '_' + j, HeapHolder.big(i * 100 + j)); }
    m.putAll(part);
}
