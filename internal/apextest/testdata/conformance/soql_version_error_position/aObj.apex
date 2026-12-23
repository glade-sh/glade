Integer a = 1;
  List<SObject> found = [SELECT Id FROM Missing__c WHERE FORMULA('AnnualRevenue - NumberOfEmployees') > 5];
System.debug('OBS|ran');
