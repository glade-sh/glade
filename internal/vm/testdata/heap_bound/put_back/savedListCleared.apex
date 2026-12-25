HeapSavedLists.fill(60);
HeapSavedLists.change = 'clear';
insert HeapSavedLists.rows;
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
HeapSavedLists.change = 'clear';
Database.update(HeapSavedLists.rows, false);
for (Integer i = 0; i < 20; i++) { HeapHolder.grow(HeapHolder.cache, i); }
