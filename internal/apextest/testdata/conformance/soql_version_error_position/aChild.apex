Integer a = 1;
  List<Account> found = [SELECT Id, (SELECT Id FROM Opportunities WHERE FORMULA('Amount - Probability') > 5) FROM Account];
System.debug('OBS|ran');
