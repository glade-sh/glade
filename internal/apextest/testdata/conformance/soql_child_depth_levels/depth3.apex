List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel FROM Assets) FROM Contacts) FROM Account];
System.debug('DEPTH_OK levels=3 rows=' + rows.size());
