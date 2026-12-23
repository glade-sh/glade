List<Account> a =
    [SELECT Id, (SELECT Id FROM Contacts WITH SYSTEM_MODE) FROM Account];
System.debug('OBS|ok');
