@IsTest
private class N1SnFormSemiField {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id FROM Account WHERE Id IN (SELECT Nope__c FROM Opportunity WHERE FORMULA('Amount - Probability') > 5)];
    System.assert(false, 'OBS|ok');
  }
}
