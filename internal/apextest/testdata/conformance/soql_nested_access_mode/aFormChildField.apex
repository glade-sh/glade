List<Account> a =
    [SELECT Id, (SELECT Id, Nope__c FROM Opportunities WHERE FORMULA('Amount - Probability') > 5) FROM Account];
System.debug('OBS|ok');
