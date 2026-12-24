@IsTest private class LjeSetupRaiseBatchTest {
  @TestSetup static void make() { Test.startTest(); LjeLog.go('b1', 'raise'); }
  @IsTest static void look() { System.assert(false, LjeLog.names() + ' ' + LjeLog.jobs() + ' seen=' + String.join(LjeLog.seen, '/')); }
}
