Integer a = 1;
  List<Account> found = [SELECT Id, Missing__c FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5];
System.debug('OBS|ran');
