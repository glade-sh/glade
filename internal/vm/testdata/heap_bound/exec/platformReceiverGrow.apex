HeapGrowthShapes shapes = new HeapGrowthShapes();
Integer total = shapes.platformReceiver(50);
HttpRequest request = new HttpRequest();
for (Integer i = 0; i < 120; i++) {
    request.setHeader('X-Header-' + i, HeapHolder.big(i));
}
