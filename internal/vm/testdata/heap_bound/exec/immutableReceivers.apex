HeapGrowthShapes shapes = new HeapGrowthShapes();
Integer total = shapes.immutableReceivers(40) + shapes.recordReads(60) + shapes.describeReads(12);
List<Date> days = new List<Date>();
List<String> texts = new List<String>();
for (Integer i = 0; i < 120; i++) {
    days.add(Date.newInstance(2026, 1, 1).addDays(i));
    texts.add(HeapHolder.big(i));
}
