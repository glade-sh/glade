List<Account> a =
    [SELECT Id, Nope__c, (SELECT Id FROM Contacts WITH SECURITY_ENFORCED) FROM Account];
System.debug('OBS|ok');
