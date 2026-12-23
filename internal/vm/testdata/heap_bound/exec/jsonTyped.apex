List<HeapHolder> keep = new List<HeapHolder>();
for (Integer i = 0; i < 200; i++) {
    HeapHolder h = (HeapHolder) JSON.deserialize(JSON.serialize(new HeapHolder(HeapHolder.big(i))), HeapHolder.class);
    keep.add(h);
}
