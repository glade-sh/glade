@IsTest private class FwjInSchedTest {
  @IsTest static void asyncStop() { Test.startTest(); FwjLog.go('s2', 'put async'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pastStop() { Test.startTest(); FwjLog.go('s2', 'put past'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void soonStop() { Test.startTest(); FwjLog.go('s2', 'put soon'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void farStop() { Test.startTest(); FwjLog.go('s2', 'put far'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void neverStop() { Test.startTest(); FwjLog.go('s2', 'put never'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void bothStop() { Test.startTest(); FwjLog.go('s2', 'put both'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void twoStop() { Test.startTest(); FwjLog.go('s2', 'put two'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void changeStop() { Test.startTest(); FwjLog.go('s2', 'put change'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void goneStop() { Test.startTest(); FwjLog.go('s2', 'put gone'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pausePastStop() { Test.startTest(); FwjLog.go('s2', 'put pausePast'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pauseFarStop() { Test.startTest(); FwjLog.go('s2', 'put pauseFar'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void listenStop() { Test.startTest(); FwjLog.go('s2', 'put listen'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void heardStop() { Test.startTest(); FwjLog.go('s2', 'put heard'); FwjLog.stop(); FwjLog.tell(); }
}
