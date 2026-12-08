List<Account> rows = [SELECT Name,(SELECT LastName FROM Contacts) FROM Account];
System.debug('DEPTH_OK levels=2 rows=' + rows.size());
