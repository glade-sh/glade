List<Account> rows = [SELECT Id FROM Account WHERE Id IN
    (SELECT AccountId, (SELECT Id, (SELECT Id FROM CaseComments) FROM Cases)
     FROM Contact)];
