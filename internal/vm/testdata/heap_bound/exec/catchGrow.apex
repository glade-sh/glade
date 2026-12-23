List<String> kept = new List<String>();
Integer caught = 0;
for (Integer i = 0; i < 300; i++) {
    try {
        kept.add(HeapHolder.big(i));
        if (Math.mod(i, 4) == 0) { Integer z = 1 / (i - i); }
        kept.add('ok' + i);
    } catch (Exception e) {
        caught++;
        kept.add(e.getMessage());
    } finally {
        kept.add('f' + i);
    }
}
System.debug(caught);
