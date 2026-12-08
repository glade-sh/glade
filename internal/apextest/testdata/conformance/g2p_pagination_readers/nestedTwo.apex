System.assertEquals(1, new G2CReaders.InnerTwo().read('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'nestedTwo one');
System.assertEquals(0, new G2CReaders.InnerTwo().read('SELECT Id FROM User WHERE Id = null'), 'nestedTwo empty');
