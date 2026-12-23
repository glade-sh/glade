Integer a = 1;
  List<Account> found = [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5 WITH SECURITY_ENFORCED];
System.debug('OBS|ran');
