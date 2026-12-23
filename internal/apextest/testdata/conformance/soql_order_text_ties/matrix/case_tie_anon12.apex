Savepoint sp = Database.setSavepoint();
Set<Id> ids = CaseTieKit.accounts(CaseTieKit.names(12), 'Name');
String out = CaseTieKit.run('SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name', ids) + ' desc=' + CaseTieKit.run('SELECT Id FROM Account WHERE Id IN :ids ORDER BY Name DESC', ids);
Database.rollback(sp);
System.debug('OBS asc=' + out);
