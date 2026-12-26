HeapShelf mine = new HeapShelf(); mine.rows = HeapHolder.fresh(2, 1);
HeapShelf.kept = new HeapShelf(); HeapShelf.kept.rows = mine.rows;
for (Integer i = 0; i < 200; i++) { HeapShelf.grow(i); }
System.assertEquals(202, HeapShelf.count(mine)); System.assertEquals(202, HeapShelf.count(HeapShelf.kept));
