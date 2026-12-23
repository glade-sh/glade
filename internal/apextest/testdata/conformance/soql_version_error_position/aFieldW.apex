Integer a = 1;
  List<Account> found = [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5 AND Missing__c = 1];
System.debug('OBS|ran');
