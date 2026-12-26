@IsTest private class FwjOrderTest {
  @IsTest static void asyncNone() { FwjLog.go('q1', 'none'); FwjLog.put('async'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncNoneChild() { FwjLog.plan('async Later', 'q2'); FwjLog.put('async'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncStart() { FwjLog.go('q1', 'none'); Test.startTest(); FwjLog.put('async'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncStartChild() { FwjLog.plan('async Later', 'q2'); Test.startTest(); FwjLog.put('async'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncPre() { FwjLog.go('q1', 'none'); FwjLog.put('async'); Test.startTest(); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncPreChild() { FwjLog.plan('async Later', 'q2'); FwjLog.put('async'); Test.startTest(); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncLeft() { FwjLog.go('q1', 'none'); Test.startTest(); Test.stopTest(); FwjLog.put('async'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncLeftChild() { FwjLog.plan('async Later', 'q2'); Test.startTest(); Test.stopTest(); FwjLog.put('async'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncStop() { FwjLog.plan('async Later', 'q2'); Test.startTest(); FwjLog.go('q1', 'none'); FwjLog.put('async'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s5', 'none'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pastNone() { FwjLog.go('q1', 'none'); FwjLog.put('past'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastNoneChild() { FwjLog.plan('timed Timer', 'q2'); FwjLog.put('past'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastStart() { FwjLog.go('q1', 'none'); Test.startTest(); FwjLog.put('past'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastStartChild() { FwjLog.plan('timed Timer', 'q2'); Test.startTest(); FwjLog.put('past'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastPre() { FwjLog.go('q1', 'none'); FwjLog.put('past'); Test.startTest(); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastPreChild() { FwjLog.plan('timed Timer', 'q2'); FwjLog.put('past'); Test.startTest(); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastLeft() { FwjLog.go('q1', 'none'); Test.startTest(); Test.stopTest(); FwjLog.put('past'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastLeftChild() { FwjLog.plan('timed Timer', 'q2'); Test.startTest(); Test.stopTest(); FwjLog.put('past'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastStop() { FwjLog.plan('timed Timer', 'q2'); Test.startTest(); FwjLog.go('q1', 'none'); FwjLog.put('past'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s5', 'none'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void bothNone() { FwjLog.go('q1', 'none'); FwjLog.put('both'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothNoneChild() { FwjLog.plan('both Later', 'q2'); FwjLog.put('both'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothStart() { FwjLog.go('q1', 'none'); Test.startTest(); FwjLog.put('both'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothStartChild() { FwjLog.plan('both Later', 'q2'); Test.startTest(); FwjLog.put('both'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothPre() { FwjLog.go('q1', 'none'); FwjLog.put('both'); Test.startTest(); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothPreChild() { FwjLog.plan('both Later', 'q2'); FwjLog.put('both'); Test.startTest(); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothLeft() { FwjLog.go('q1', 'none'); Test.startTest(); Test.stopTest(); FwjLog.put('both'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothLeftChild() { FwjLog.plan('both Later', 'q2'); Test.startTest(); Test.stopTest(); FwjLog.put('both'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothStop() { FwjLog.plan('both Later', 'q2'); Test.startTest(); FwjLog.go('q1', 'none'); FwjLog.put('both'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s5', 'none'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pausePastNone() { FwjLog.go('q1', 'none'); FwjLog.put('pausePast'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastNoneChild() { FwjLog.plan('pause after', 'q2'); FwjLog.put('pausePast'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastStart() { FwjLog.go('q1', 'none'); Test.startTest(); FwjLog.put('pausePast'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastStartChild() { FwjLog.plan('pause after', 'q2'); Test.startTest(); FwjLog.put('pausePast'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastPre() { FwjLog.go('q1', 'none'); FwjLog.put('pausePast'); Test.startTest(); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastPreChild() { FwjLog.plan('pause after', 'q2'); FwjLog.put('pausePast'); Test.startTest(); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastLeft() { FwjLog.go('q1', 'none'); Test.startTest(); Test.stopTest(); FwjLog.put('pausePast'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastLeftChild() { FwjLog.plan('pause after', 'q2'); Test.startTest(); Test.stopTest(); FwjLog.put('pausePast'); FwjLog.go('q4', 'none'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastStop() { FwjLog.plan('pause after', 'q2'); Test.startTest(); FwjLog.go('q1', 'none'); FwjLog.put('pausePast'); FwjLog.go('f3', 'none'); FwjLog.go('q4', 'none'); FwjLog.go('s5', 'none'); FwjLog.stop(); FwjLog.tell(); }
}
