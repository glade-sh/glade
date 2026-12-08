System.assertEquals(1, new G2CReaders.InnerOne().read('SELECT Id FROM User WHERE Id = \'' + String.valueOf(UserInfo.getUserId()) + '\''), 'nestedOne one');
System.assertEquals(0, new G2CReaders.InnerOne().read('SELECT Id FROM User WHERE Id = null'), 'nestedOne empty');
