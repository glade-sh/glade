@IsTest
private class N1SnUserSemi {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WITH USER_MODE)];
    System.assert(false, 'OBS|ok');
  }
}
