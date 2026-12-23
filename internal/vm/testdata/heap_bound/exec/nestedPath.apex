HeapHolder root = new HeapHolder();
root.child = new HeapHolder();
root.child.child = new HeapHolder();
for (Integer i = 0; i < 200; i++) { root.child.child.items.add(HeapHolder.big(i)); }
