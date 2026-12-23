@IsTest private class N1FcTwo { @IsTest static void observe() {
  Integer a = 1;
  List<Account> x = [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5];
    List<Account> y = [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5];
  System.assert(false, 'OBS|ran');
} }
