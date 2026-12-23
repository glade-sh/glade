@IsTest
private class N1SnFormChildField {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id, (SELECT Id, Nope__c FROM Opportunities WHERE FORMULA('Amount - Probability') > 5) FROM Account];
    System.assert(false, 'OBS|ok');
  }
}
