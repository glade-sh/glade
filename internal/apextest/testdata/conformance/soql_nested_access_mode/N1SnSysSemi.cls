@IsTest
private class N1SnSysSemi {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WITH SYSTEM_MODE)];
    System.assert(false, 'OBS|ok');
  }
}
