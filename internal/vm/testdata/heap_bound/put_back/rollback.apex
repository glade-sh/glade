HeapPutBack.fill(40);
HeapSavedLists.fill(40);
insert HeapSavedLists.rows;
Savepoint before = Database.setSavepoint();
HeapSavedLists.change = 'clear';
update HeapSavedLists.rows;
Database.rollback(before);
for (Integer i = 0; i < 100; i++) { HeapHolder.grow(HeapHolder.cache, i); }
