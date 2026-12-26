@IsTest private class FwjSetupPausePastTest {
  @TestSetup static void make() { FwjLog.put('pausePast'); }
  @IsTest static void look() { FwjLog.tell(); }
  @IsTest static void late() { FwjLog.go('s1', 'tell'); }
  @IsTest static void stop() { Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
}
