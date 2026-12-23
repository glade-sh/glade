List<Schema.DataCategoryGroupSobjectTypePair> pairs = new List<Schema.DataCategoryGroupSobjectTypePair>();
for (Integer i = 0; i < 150; i++) {
    Schema.DataCategoryGroupSobjectTypePair pair = new Schema.DataCategoryGroupSobjectTypePair();
    pairs.add(pair);
    pair.setSobject(HeapHolder.big(i));
    pair.setDataCategoryGroupName('group' + i);
}
Schema.Account held = new Schema.Account();
for (Integer i = 0; i < 40; i++) {
    held.put('Description', HeapHolder.big(i));
}
