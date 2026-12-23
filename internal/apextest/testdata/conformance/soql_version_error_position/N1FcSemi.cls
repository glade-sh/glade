@IsTest private class N1FcSemi { @IsTest static void observe() {
  Integer a = 1;
  List<Account> found = [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Opportunity WHERE FORMULA('Amount - Probability') > 5)];
  System.assert(false, 'OBS|ran');
} }
