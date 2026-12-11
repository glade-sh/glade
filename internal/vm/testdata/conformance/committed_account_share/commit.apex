Id reader = [SELECT Id FROM User WHERE LastName='CommittedShareReader'].Id;
System.assertNotEquals(UserInfo.getUserId(), reader);
CommittedContactSeed.insertSharedRecords(reader);
System.debug('BIND|reader|' + reader);
