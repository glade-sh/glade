List<Account> a =
    [SELECT Id, (SELECT Id FROM Contacts WITH SECURITY_ENFORCED) FROM Account];
System.debug('OBS|ok');
