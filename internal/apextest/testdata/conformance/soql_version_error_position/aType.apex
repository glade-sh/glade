Integer a = 1;
  Integer found = [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5];
System.debug('OBS|ran');
