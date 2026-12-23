Integer n = 0;
  for (Account a : [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5]) n++;
System.debug('OBS|ran');
