String s = '';
List<String> parts = new List<String>();
for (Integer i = 0; i < 300; i++) {
    s += 'seg' + i + ',';
    parts = s.split(',');
    String j = String.join(parts, '|');
    if (Math.mod(i, 50) == 0) { parts.add(j); HeapHolder.cache.add(j); }
}
String t = s.toUpperCase() + s.reverse();
HeapHolder.bigText = t.substring(0, t.length() / 2);
