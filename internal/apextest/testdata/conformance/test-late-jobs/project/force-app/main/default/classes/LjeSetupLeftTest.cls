@IsTest private class LjeSetupLeftTest {
  @TestSetup static void make() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'save'); LjeLog.go('f1', 'save'); LjeLog.go('b1', 'save'); LjeLog.go('s1', 'save'); }
  @IsTest static void look() { System.assert(false, LjeLog.names() + ' ' + LjeLog.jobs() + ' seen=' + String.join(LjeLog.seen, '/')); }
}
