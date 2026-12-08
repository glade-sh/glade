Savepoint fgDmlCaptureSavepoint = Database.setSavepoint();
AccountHistory row = new AccountHistory(Field='Name');
System.debug('OBSERVED|accepted');

Database.rollback(fgDmlCaptureSavepoint);
