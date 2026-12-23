List<String> shared = new List<String>();
List<List<String>> holders = new List<List<String>>();
String longOne = HeapHolder.big(1);
for (Integer i = 0; i < 300; i++) {
    holders.add(shared);
    shared.add(longOne);
    if (Math.mod(i, 10) == 0) { holders.add(shared.clone()); }
    if (Math.mod(i, 25) == 0) { shared = new List<String>(shared); }
}
Set<String> uniq = new Set<String>(shared);
uniq.addAll(holders[0]);
