Savepoint sp = Database.setSavepoint();
insert new Account(Name = 'Cts anonymous trigger');
String value = CtsHelper.lastValue;
Database.rollback(sp);
System.debug('OBS ' + value);
