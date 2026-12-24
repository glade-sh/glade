@IsTest private class LjeSetupStartTest {
  @TestSetup static void make() { Test.startTest(); LjeLog.go('q1', 'save'); LjeLog.go('f1', 'save'); LjeLog.go('b1', 'save'); LjeLog.go('s1', 'save'); }
  @IsTest static void look() { System.assert(false, LjeLog.names() + ' ' + LjeLog.jobs() + ' seen=' + String.join(LjeLog.seen, '/')); }
  @IsTest static void lateQueue() { LjeLog.go('q9', 'read,jobs,tell'); }
  @IsTest static void lateSched() { LjeLog.go('s9', 'read,jobs,tell'); }
  @IsTest static void lateSame() { LjeLog.plan('s1', 'raise'); LjeLog.launch('s1'); }
  @IsTest static void lateStart() { Test.startTest(); LjeLog.go('q9', 'read,jobs,tell'); }
}
