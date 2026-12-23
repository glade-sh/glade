@IsTest private class N1FcEnfField { @IsTest static void observe() {
  Integer a = 1;
  List<Account> found = [SELECT Id, Missing__c FROM Account WITH SECURITY_ENFORCED];
  System.assert(false, 'OBS|ran');
} }
