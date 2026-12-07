List<Account> rows = [SELECT Id,
    (SELECT Id, (SELECT Id FROM Cases) FROM Contacts),
    (SELECT Id, (SELECT Id FROM CaseComments) FROM Cases)
    FROM Account];
