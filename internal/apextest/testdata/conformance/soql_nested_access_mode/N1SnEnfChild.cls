@IsTest
private class N1SnEnfChild {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id, (SELECT Id FROM Contacts WITH SECURITY_ENFORCED) FROM Account];
    System.assert(false, 'OBS|ok');
  }
}
