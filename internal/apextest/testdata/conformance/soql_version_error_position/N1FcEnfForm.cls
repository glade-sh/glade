@IsTest private class N1FcEnfForm { @IsTest static void observe() {
  Integer a = 1;
  List<Account> found = [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5 WITH SECURITY_ENFORCED];
  System.assert(false, 'OBS|ran');
} }
