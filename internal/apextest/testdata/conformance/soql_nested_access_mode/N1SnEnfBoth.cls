@IsTest
private class N1SnEnfBoth {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id, (SELECT Id FROM Contacts WITH SECURITY_ENFORCED) FROM Account WITH SECURITY_ENFORCED];
    System.assert(false, 'OBS|ok');
  }
}
