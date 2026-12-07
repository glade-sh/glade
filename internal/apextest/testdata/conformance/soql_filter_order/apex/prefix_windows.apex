Savepoint sp = Database.setSavepoint();
System.debug('OUT:' + OrderFilterPrefixWindow.capture());
Database.rollback(sp);
