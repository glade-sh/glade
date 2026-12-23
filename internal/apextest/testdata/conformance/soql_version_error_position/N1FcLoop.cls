@IsTest private class N1FcLoop { @IsTest static void observe() {
  Integer n = 0;
  for (Account a : [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5]) n++;
  System.assert(false, 'OBS|ran');
} }
