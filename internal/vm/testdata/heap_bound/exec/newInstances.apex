Type holderType = Type.forName('HeapHolder');
List<HeapHolder> kept = new List<HeapHolder>();
for (Integer i = 0; i < 120; i++) {
    HeapHolder holder = (HeapHolder) holderType.newInstance();
    holder.text = HeapHolder.big(i);
    holder.items.add('item ' + i);
    kept.add(holder);
    HeapGrowthShapes shapes = new HeapGrowthShapes();
    kept.add(new HeapHolder(shapes.label + shapes.note));
}
