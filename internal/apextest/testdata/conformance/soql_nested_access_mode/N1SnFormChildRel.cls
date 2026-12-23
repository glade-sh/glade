@IsTest
private class N1SnFormChildRel {
  @IsTest static void run() {
    List<Account> a =
      [SELECT Id, (SELECT Id FROM Missings__r WHERE FORMULA('Amount - Probability') > 5) FROM Account];
    System.assert(false, 'OBS|ok');
  }
}
