Integer a = 1;
  List<Account> found = [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Opportunity WHERE FORMULA('Amount - Probability') > 5)];
System.debug('OBS|ran');
