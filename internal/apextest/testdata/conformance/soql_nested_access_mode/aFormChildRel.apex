List<Account> a =
    [SELECT Id, (SELECT Id FROM Missings__r WHERE FORMULA('Amount - Probability') > 5) FROM Account];
System.debug('OBS|ok');
