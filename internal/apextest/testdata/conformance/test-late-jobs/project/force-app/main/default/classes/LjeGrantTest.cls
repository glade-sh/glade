@IsTest private class LjeGrantTest {
  @TestSetup static void make() { LjeGrant.make(); }
  @IsTest static void queueNone() { System.runAs(LjeGrant.find()) { LjeLog.go('q1', 'rights,tell'); } }
  @IsTest static void queueStart() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.go('q1', 'rights,tell'); } }
  @IsTest static void queueLeft() { System.runAs(LjeGrant.find()) { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'rights,tell'); } }
  @IsTest static void queueStop() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.go('q1', 'rights,tell'); Test.stopTest(); LjeLog.phase = 'end'; } }
  @IsTest static void queueStopOutside() { Test.startTest(); System.runAs(LjeGrant.find()) { LjeLog.go('q1', 'rights,tell'); } Test.stopTest(); }
  @IsTest static void futureNone() { System.runAs(LjeGrant.find()) { LjeLog.go('f1', 'rights,tell'); } }
  @IsTest static void futureStart() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.go('f1', 'rights,tell'); } }
  @IsTest static void futureLeft() { System.runAs(LjeGrant.find()) { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('f1', 'rights,tell'); } }
  @IsTest static void futureStop() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.go('f1', 'rights,tell'); Test.stopTest(); LjeLog.phase = 'end'; } }
  @IsTest static void futureStopOutside() { Test.startTest(); System.runAs(LjeGrant.find()) { LjeLog.go('f1', 'rights,tell'); } Test.stopTest(); }
  @IsTest static void batchNone() { System.runAs(LjeGrant.find()) { LjeLog.go('b1', 'rights,tell'); } }
  @IsTest static void batchStart() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.go('b1', 'rights,tell'); } }
  @IsTest static void batchLeft() { System.runAs(LjeGrant.find()) { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('b1', 'rights,tell'); } }
  @IsTest static void batchStop() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.go('b1', 'rights,tell'); Test.stopTest(); LjeLog.phase = 'end'; } }
  @IsTest static void batchStopOutside() { Test.startTest(); System.runAs(LjeGrant.find()) { LjeLog.go('b1', 'rights,tell'); } Test.stopTest(); }
  @IsTest static void schedNone() { System.runAs(LjeGrant.find()) { LjeLog.go('s1', 'rights,tell'); } }
  @IsTest static void schedStart() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.go('s1', 'rights,tell'); } }
  @IsTest static void schedLeft() { System.runAs(LjeGrant.find()) { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'rights,tell'); } }
  @IsTest static void schedStop() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.go('s1', 'rights,tell'); Test.stopTest(); LjeLog.phase = 'end'; } }
  @IsTest static void schedStopOutside() { Test.startTest(); System.runAs(LjeGrant.find()) { LjeLog.go('s1', 'rights,tell'); } Test.stopTest(); }
  @IsTest static void schedToBatchStop() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.plan('b2', 'rights,tell'); LjeLog.go('s1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; } }
  @IsTest static void schedToQueueStop() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.plan('q2', 'rights,tell'); LjeLog.go('s1', 'go q2'); Test.stopTest(); LjeLog.phase = 'end'; } }
  @IsTest static void schedToFutureStop() { System.runAs(LjeGrant.find()) { Test.startTest(); LjeLog.plan('f2', 'rights,tell'); LjeLog.go('s1', 'go f2'); Test.stopTest(); LjeLog.phase = 'end'; } }
  @IsTest static void body() { System.runAs(LjeGrant.find()) { LjeLog.plan('x', 'rights,tell'); LjeLog.act('x'); } }
}
