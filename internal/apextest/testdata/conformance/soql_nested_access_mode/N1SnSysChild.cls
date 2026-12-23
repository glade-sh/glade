@IsTest
private class N1SnSysChild {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id, (SELECT Id FROM Contacts WITH SYSTEM_MODE) FROM Account];
    System.assert(false, 'OBS|ok');
  }
}
