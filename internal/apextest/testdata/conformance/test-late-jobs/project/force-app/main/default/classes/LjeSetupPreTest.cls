@IsTest private class LjeSetupPreTest {
  @TestSetup static void make() { LjeLog.go('q1', 'save'); LjeLog.go('f1', 'save'); LjeLog.go('b1', 'save'); LjeLog.go('s1', 'save'); Test.startTest(); }
  @IsTest static void look() { System.assert(false, LjeLog.names() + ' ' + LjeLog.jobs() + ' seen=' + String.join(LjeLog.seen, '/')); }
}
