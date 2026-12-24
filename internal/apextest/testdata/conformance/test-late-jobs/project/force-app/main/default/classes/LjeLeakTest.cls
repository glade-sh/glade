@IsTest private class LjeLeakTest {
  @IsTest static void run0() { System.assertEquals('accounts= jobs= crons= seen=0', LjeLog.names() + ' ' + LjeLog.jobs() + ' seen=' + LjeLog.seen.size()); Test.startTest(); LjeLog.plan('q3', 'read,jobs,tell'); LjeLog.go('s1', 'save,go q3'); LjeLog.go('q1', 'save'); }
  @IsTest static void run1() { System.assertEquals('accounts= jobs= crons= seen=0', LjeLog.names() + ' ' + LjeLog.jobs() + ' seen=' + LjeLog.seen.size()); Test.startTest(); LjeLog.plan('q3', 'read,jobs,tell'); LjeLog.go('s1', 'save,go q3'); LjeLog.go('q1', 'save'); }
  @IsTest static void run2() { System.assertEquals('accounts= jobs= crons= seen=0', LjeLog.names() + ' ' + LjeLog.jobs() + ' seen=' + LjeLog.seen.size()); Test.startTest(); LjeLog.plan('q3', 'read,jobs,tell'); LjeLog.go('s1', 'save,go q3'); LjeLog.go('q1', 'save'); }
}
