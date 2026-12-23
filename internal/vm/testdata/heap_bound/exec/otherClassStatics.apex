HeapGrowthShapes shapes = new HeapGrowthShapes();
Integer total = 0;
for (Integer i = 0; i < 60; i++) {
    total += shapes.otherClassStatics(2);
    total += shapes.staticMapWrites(i);
    HeapHolder.cache.add(HeapHolder.big(i));
}
