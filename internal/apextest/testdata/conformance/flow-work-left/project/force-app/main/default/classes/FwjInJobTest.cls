@IsTest private class FwjInJobTest {
  @IsTest static void asyncLeft() { FwjLog.go('q1', 'put async'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncStop() { Test.startTest(); FwjLog.go('q1', 'put async'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pastLeft() { FwjLog.go('q1', 'put past'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastStop() { Test.startTest(); FwjLog.go('q1', 'put past'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void soonLeft() { FwjLog.go('q1', 'put soon'); FwjLog.go('s1', 'tell'); }
  @IsTest static void soonStop() { Test.startTest(); FwjLog.go('q1', 'put soon'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void farLeft() { FwjLog.go('q1', 'put far'); FwjLog.go('s1', 'tell'); }
  @IsTest static void farStop() { Test.startTest(); FwjLog.go('q1', 'put far'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void neverLeft() { FwjLog.go('q1', 'put never'); FwjLog.go('s1', 'tell'); }
  @IsTest static void neverStop() { Test.startTest(); FwjLog.go('q1', 'put never'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void bothLeft() { FwjLog.go('q1', 'put both'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothStop() { Test.startTest(); FwjLog.go('q1', 'put both'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void twoLeft() { FwjLog.go('q1', 'put two'); FwjLog.go('s1', 'tell'); }
  @IsTest static void twoStop() { Test.startTest(); FwjLog.go('q1', 'put two'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void changeLeft() { FwjLog.go('q1', 'put change'); FwjLog.go('s1', 'tell'); }
  @IsTest static void changeStop() { Test.startTest(); FwjLog.go('q1', 'put change'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void goneLeft() { FwjLog.go('q1', 'put gone'); FwjLog.go('s1', 'tell'); }
  @IsTest static void goneStop() { Test.startTest(); FwjLog.go('q1', 'put gone'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pausePastLeft() { FwjLog.go('q1', 'put pausePast'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastStop() { Test.startTest(); FwjLog.go('q1', 'put pausePast'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pauseFarLeft() { FwjLog.go('q1', 'put pauseFar'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pauseFarStop() { Test.startTest(); FwjLog.go('q1', 'put pauseFar'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void listenLeft() { FwjLog.go('q1', 'put listen'); FwjLog.go('s1', 'tell'); }
  @IsTest static void listenStop() { Test.startTest(); FwjLog.go('q1', 'put listen'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void heardLeft() { FwjLog.go('q1', 'put heard'); FwjLog.go('s1', 'tell'); }
  @IsTest static void heardStop() { Test.startTest(); FwjLog.go('q1', 'put heard'); FwjLog.stop(); FwjLog.tell(); }
}
