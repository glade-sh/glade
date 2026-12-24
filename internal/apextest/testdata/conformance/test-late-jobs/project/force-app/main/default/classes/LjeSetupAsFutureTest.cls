@IsTest private class LjeSetupAsFutureTest {
  @TestSetup static void make() { User u = LjeUser.make(); System.runAs(u) { LjeLog.go('f1', 'save'); } }
  @IsTest static void look() { User u = [SELECT Id FROM User WHERE Alias = 'late' LIMIT 1]; Integer own = [SELECT COUNT() FROM Account WHERE CreatedById = :u.Id]; System.assert(false, 'created by the user: ' + own + ' of ' + [SELECT COUNT() FROM Account]); }
}
