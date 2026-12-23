HeapGrowthShapes shapes = new HeapGrowthShapes().fill(60);
Integer total = shapes.implicitFields(80);
total += shapes.keySetUpdates(40);
total += shapes.helperFrames(30);
List<String> pad = new List<String>();
for (Integer i = 0; i < 60; i++) { pad.add(HeapHolder.big(i)); }
