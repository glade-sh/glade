HeapSavedLists.fill(60);
HeapSavedLists.change = 'shrink';
insert HeapSavedLists.rows;
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
HeapSavedLists.change = 'shrink';
Database.update(HeapSavedLists.rows, false);
for (Integer i = 0; i < 20; i++) { HeapHolder.grow(HeapHolder.cache, i); }
