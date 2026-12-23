List<Account> a =
    [SELECT Id FROM Account WHERE Id IN (SELECT Nope__c FROM Opportunity WHERE FORMULA('Amount - Probability') > 5)];
System.debug('OBS|ok');
