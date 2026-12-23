@IsTest private class N1FcInit {
  static List<Account> held = [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5];
  @IsTest static void observe() { System.assert(false, 'OBS|ran'); }
}
