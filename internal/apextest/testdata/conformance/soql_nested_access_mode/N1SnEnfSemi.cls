@IsTest
private class N1SnEnfSemi {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WITH SECURITY_ENFORCED)];
    System.assert(false, 'OBS|ok');
  }
}
