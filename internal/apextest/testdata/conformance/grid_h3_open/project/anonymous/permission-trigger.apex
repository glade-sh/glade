Savepoint beforeInsert = Database.setSavepoint();
insert new Account(Name = 'H3 permission trigger');
Database.rollback(beforeInsert);
