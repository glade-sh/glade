List<Account> a =
    [SELECT Id, (SELECT Id FROM Contacts WITH USER_MODE) FROM Account];
System.debug('OBS|ok');
