Integer a = 1;
  System.debug(String.valueOf([ SELECT COUNT() FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5]));
System.debug('OBS|ran');
