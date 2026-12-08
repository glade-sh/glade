List<Account> rows = [SELECT Name,(SELECT LastName,(SELECT AssetLevel,(SELECT Description FROM WorkOrders) FROM Assets) FROM Contacts) FROM Account];
System.debug('DEPTH_OK levels=4 rows=' + rows.size());
