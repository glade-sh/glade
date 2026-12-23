HeapHolder root = new HeapHolder();
HeapHolder cur = root;
for (Integer i = 0; i < 200; i++) { cur.child = new HeapHolder(HeapHolder.big(i)); cur = cur.child; }
