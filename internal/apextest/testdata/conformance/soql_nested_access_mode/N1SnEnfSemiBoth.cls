@IsTest
private class N1SnEnfSemiBoth {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WITH SECURITY_ENFORCED) WITH SECURITY_ENFORCED];
    System.assert(false, 'OBS|ok');
  }
}
