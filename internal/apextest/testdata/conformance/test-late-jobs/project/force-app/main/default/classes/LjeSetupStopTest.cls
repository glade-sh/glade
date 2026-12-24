@IsTest private class LjeSetupStopTest {
  @TestSetup static void make() { Test.startTest(); LjeLog.go('q1', 'save'); LjeLog.go('f1', 'save'); LjeLog.go('b1', 'save'); LjeLog.go('s1', 'save'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void look() { System.assert(false, LjeLog.names() + ' ' + LjeLog.jobs() + ' seen=' + String.join(LjeLog.seen, '/')); }
}
