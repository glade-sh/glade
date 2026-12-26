@IsTest private class FwjSetupAsyncTest {
  @TestSetup static void make() { FwjLog.put('async'); }
  @IsTest static void look() { FwjLog.tell(); }
  @IsTest static void late() { FwjLog.go('s1', 'tell'); }
  @IsTest static void stop() { Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
}
