@IsTest
private class N1SnFormSemiObj {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Missing__c WHERE FORMULA('Amount - Probability') > 5)];
    System.assert(false, 'OBS|ok');
  }
}
