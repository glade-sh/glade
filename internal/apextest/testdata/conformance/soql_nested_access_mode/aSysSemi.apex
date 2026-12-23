List<Account> a =
    [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WITH SYSTEM_MODE)];
System.debug('OBS|ok');
