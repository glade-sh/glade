@IsTest private class LjeSetupRaiseQueueTest {
  @TestSetup static void make() { Test.startTest(); LjeLog.go('q1', 'raise'); }
  @IsTest static void look() { System.assert(false, LjeLog.names() + ' ' + LjeLog.jobs() + ' seen=' + String.join(LjeLog.seen, '/')); }
}
