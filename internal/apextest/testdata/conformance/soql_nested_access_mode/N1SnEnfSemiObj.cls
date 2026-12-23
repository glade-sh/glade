@IsTest
private class N1SnEnfSemiObj {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Missing__c WITH SECURITY_ENFORCED)];
    System.assert(false, 'OBS|ok');
  }
}
