@IsTest private class FwjFailTest {
  @IsTest static void asyncNone() { FwjLog.plan('async Later', 'raise'); FwjLog.put('async'); }
  @IsTest static void asyncNoneSee() { FwjLog.plan('async Later', 'raise'); FwjLog.put('async'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncStart() { FwjLog.plan('async Later', 'raise'); Test.startTest(); FwjLog.put('async'); }
  @IsTest static void asyncStartSee() { FwjLog.plan('async Later', 'raise'); Test.startTest(); FwjLog.put('async'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncPre() { FwjLog.plan('async Later', 'raise'); FwjLog.put('async'); Test.startTest(); }
  @IsTest static void asyncPreSee() { FwjLog.plan('async Later', 'raise'); FwjLog.put('async'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncLeft() { FwjLog.plan('async Later', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('async'); }
  @IsTest static void asyncLeftSee() { FwjLog.plan('async Later', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('async'); FwjLog.go('s1', 'tell'); }
  @IsTest static void asyncStop() { FwjLog.plan('async Later', 'raise'); Test.startTest(); FwjLog.put('async'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pastNone() { FwjLog.plan('timed Timer', 'raise'); FwjLog.put('past'); }
  @IsTest static void pastNoneSee() { FwjLog.plan('timed Timer', 'raise'); FwjLog.put('past'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastStart() { FwjLog.plan('timed Timer', 'raise'); Test.startTest(); FwjLog.put('past'); }
  @IsTest static void pastStartSee() { FwjLog.plan('timed Timer', 'raise'); Test.startTest(); FwjLog.put('past'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastPre() { FwjLog.plan('timed Timer', 'raise'); FwjLog.put('past'); Test.startTest(); }
  @IsTest static void pastPreSee() { FwjLog.plan('timed Timer', 'raise'); FwjLog.put('past'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastLeft() { FwjLog.plan('timed Timer', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('past'); }
  @IsTest static void pastLeftSee() { FwjLog.plan('timed Timer', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('past'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pastStop() { FwjLog.plan('timed Timer', 'raise'); Test.startTest(); FwjLog.put('past'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void bothNone() { FwjLog.plan('both Later', 'raise'); FwjLog.put('both'); }
  @IsTest static void bothNoneSee() { FwjLog.plan('both Later', 'raise'); FwjLog.put('both'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothStart() { FwjLog.plan('both Later', 'raise'); Test.startTest(); FwjLog.put('both'); }
  @IsTest static void bothStartSee() { FwjLog.plan('both Later', 'raise'); Test.startTest(); FwjLog.put('both'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothPre() { FwjLog.plan('both Later', 'raise'); FwjLog.put('both'); Test.startTest(); }
  @IsTest static void bothPreSee() { FwjLog.plan('both Later', 'raise'); FwjLog.put('both'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothLeft() { FwjLog.plan('both Later', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('both'); }
  @IsTest static void bothLeftSee() { FwjLog.plan('both Later', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('both'); FwjLog.go('s1', 'tell'); }
  @IsTest static void bothStop() { FwjLog.plan('both Later', 'raise'); Test.startTest(); FwjLog.put('both'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pausePastNone() { FwjLog.plan('pause after', 'raise'); FwjLog.put('pausePast'); }
  @IsTest static void pausePastNoneSee() { FwjLog.plan('pause after', 'raise'); FwjLog.put('pausePast'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastStart() { FwjLog.plan('pause after', 'raise'); Test.startTest(); FwjLog.put('pausePast'); }
  @IsTest static void pausePastStartSee() { FwjLog.plan('pause after', 'raise'); Test.startTest(); FwjLog.put('pausePast'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastPre() { FwjLog.plan('pause after', 'raise'); FwjLog.put('pausePast'); Test.startTest(); }
  @IsTest static void pausePastPreSee() { FwjLog.plan('pause after', 'raise'); FwjLog.put('pausePast'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastLeft() { FwjLog.plan('pause after', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('pausePast'); }
  @IsTest static void pausePastLeftSee() { FwjLog.plan('pause after', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('pausePast'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePastStop() { FwjLog.plan('pause after', 'raise'); Test.startTest(); FwjLog.put('pausePast'); FwjLog.stop(); FwjLog.tell(); }
}
