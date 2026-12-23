@IsTest private class N1FcField { @IsTest static void observe() {
  Integer a = 1;
  List<Account> found = [SELECT Id, Missing__c FROM Account WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5];
  System.assert(false, 'OBS|ran');
} }
