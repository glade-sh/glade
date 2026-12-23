List<String> l = new List<String>();
for (Integer round = 0; round < 6; round++) {
    for (Integer i = 0; i < 40; i++) { l.add(HeapHolder.big(i + round)); }
    if (Math.mod(round, 2) == 0) { l.clear(); } else { l = new List<String>(); }
}
for (Integer i = 0; i < 400; i++) { l.add(HeapHolder.big(i)); }
