@IsTest private class N1FcFieldW { @IsTest static void observe() {
  Integer a = 1;
  List<Account> found = [SELECT Id FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5 AND Missing__c = 1];
  System.assert(false, 'OBS|ran');
} }
