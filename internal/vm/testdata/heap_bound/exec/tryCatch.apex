List<String> l = new List<String>();
for (Integer i = 0; i < 200; i++) {
    try { l.add(HeapHolder.big(i)); if (Math.mod(i, 2) == 0) { Integer z = 1 / 0; } } catch (Exception e) { l.add(e.getMessage() + HeapHolder.mid(i)); }
}
