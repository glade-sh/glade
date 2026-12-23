List<Account> a =
    [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Missing__c WITH SECURITY_ENFORCED)];
System.debug('OBS|ok');
