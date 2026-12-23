@IsTest
private class N1SnEnfChildField {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id, Nope__c, (SELECT Id FROM Contacts WITH SECURITY_ENFORCED) FROM Account];
    System.assert(false, 'OBS|ok');
  }
}
