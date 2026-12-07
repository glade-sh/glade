List<Account> rows = [SELECT G2AbsentField__c,
    (SELECT Id, (SELECT Id FROM Cases) FROM Contacts),
    (SELECT Id, (SELECT Id FROM CaseComments) FROM Cases)
    FROM Account];
