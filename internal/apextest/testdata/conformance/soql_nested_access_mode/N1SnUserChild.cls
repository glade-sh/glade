@IsTest
private class N1SnUserChild {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id, (SELECT Id FROM Contacts WITH USER_MODE) FROM Account];
    System.assert(false, 'OBS|ok');
  }
}
