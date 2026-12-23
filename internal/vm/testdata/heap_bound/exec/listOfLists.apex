List<List<String>> outerList = new List<List<String>>();
for (Integer i = 0; i < 50; i++) {
    List<String> innerList = new List<String>();
    outerList.add(innerList);
    for (Integer j = 0; j < 7; j++) { innerList.add(HeapHolder.big(i * 100 + j)); }
}
