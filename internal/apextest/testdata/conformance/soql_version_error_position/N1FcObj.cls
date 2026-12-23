@IsTest private class N1FcObj { @IsTest static void observe() {
  Integer a = 1;
  List<SObject> found = [SELECT Id FROM Missing__c WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5];
  System.assert(false, 'OBS|ran');
} }
