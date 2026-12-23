List<Account> a =
    [SELECT Id, (SELECT Id FROM Contacts WITH SECURITY_ENFORCED) FROM Account WITH SECURITY_ENFORCED];
System.debug('OBS|ok');
