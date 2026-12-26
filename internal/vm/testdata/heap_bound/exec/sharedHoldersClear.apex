HeapShelf mine = new HeapShelf(); HeapShelf.kept = new HeapShelf();
List<String> big = HeapHolder.fresh(60, 1);
mine.rows = big; HeapShelf.kept.rows = big; big = null;
HeapShelf.empty();
System.assertEquals(0, HeapShelf.count(mine)); System.assertEquals(0, HeapShelf.count(HeapShelf.kept));
List<String> more = HeapHolder.fresh(60, 2);
System.assertEquals(60, more.size());
