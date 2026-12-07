Savepoint sp = Database.setSavepoint();
insert new Account(Name = 'glade-swp-sp');
Test.startTest();
Test.stopTest();
try {
  Database.rollback(sp);
  observed = 'SPREL_SWP|ROLLBACK_OK';
} catch (Exception e) {
  observed = 'SPREL_SWP|' + e.getTypeName() + ':' + e.getMessage();
}
