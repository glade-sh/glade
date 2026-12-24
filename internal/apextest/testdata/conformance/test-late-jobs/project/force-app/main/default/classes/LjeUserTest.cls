@IsTest private class LjeUserTest {
  @IsTest static void queueNone() { User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('q1', 'user,tell'); } }
  @IsTest static void queueStart() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('q1', 'user,tell'); } }
  @IsTest static void queueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('q1', 'user,tell'); } }
  @IsTest static void queueStop() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('q1', 'user,tell'); } Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void futureNone() { User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('f1', 'user,tell'); } }
  @IsTest static void futureStart() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('f1', 'user,tell'); } }
  @IsTest static void futureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('f1', 'user,tell'); } }
  @IsTest static void futureStop() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('f1', 'user,tell'); } Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchNone() { User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('b1', 'user,tell'); } }
  @IsTest static void batchStart() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('b1', 'user,tell'); } }
  @IsTest static void batchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('b1', 'user,tell'); } }
  @IsTest static void batchStop() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('b1', 'user,tell'); } Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedNone() { User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('s1', 'user,tell'); } }
  @IsTest static void schedStart() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('s1', 'user,tell'); } }
  @IsTest static void schedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('s1', 'user,tell'); } }
  @IsTest static void schedStop() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('s1', 'user,tell'); } Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void deliverQueueNone() { LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('q1', 'user,tell'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverQueueStart() { Test.startTest(); LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('q1', 'user,tell'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('q1', 'user,tell'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverQueueStop() { Test.startTest(); LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('q1', 'user,tell'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void deliverFutureNone() { LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('f1', 'user,tell'); LjeLog.go('e1', 'go f1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverFutureStart() { Test.startTest(); LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('f1', 'user,tell'); LjeLog.go('e1', 'go f1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('f1', 'user,tell'); LjeLog.go('e1', 'go f1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverFutureStop() { Test.startTest(); LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('f1', 'user,tell'); LjeLog.go('e1', 'go f1'); Test.getEventBus().deliver(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void deliverBatchNone() { LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('b1', 'user,tell'); LjeLog.go('e1', 'go b1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverBatchStart() { Test.startTest(); LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('b1', 'user,tell'); LjeLog.go('e1', 'go b1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('b1', 'user,tell'); LjeLog.go('e1', 'go b1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverBatchStop() { Test.startTest(); LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('b1', 'user,tell'); LjeLog.go('e1', 'go b1'); Test.getEventBus().deliver(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void deliverSchedNone() { LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('s1', 'user,tell'); LjeLog.go('e1', 'go s1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverSchedStart() { Test.startTest(); LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('s1', 'user,tell'); LjeLog.go('e1', 'go s1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverSchedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('s1', 'user,tell'); LjeLog.go('e1', 'go s1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverSchedStop() { Test.startTest(); LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('s1', 'user,tell'); LjeLog.go('e1', 'go s1'); Test.getEventBus().deliver(); Test.stopTest(); LjeLog.phase = 'end'; }
}
