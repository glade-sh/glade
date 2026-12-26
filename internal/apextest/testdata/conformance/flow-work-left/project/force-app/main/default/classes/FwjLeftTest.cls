@IsTest private class FwjLeftTest {
  @IsTest static void async() { Test.startTest(); Test.stopTest(); FwjLog.put('async'); FwjLog.go('s1', 'tell'); }
  @IsTest static void past() { Test.startTest(); Test.stopTest(); FwjLog.put('past'); FwjLog.go('s1', 'tell'); }
  @IsTest static void soon() { Test.startTest(); Test.stopTest(); FwjLog.put('soon'); FwjLog.go('s1', 'tell'); }
  @IsTest static void far() { Test.startTest(); Test.stopTest(); FwjLog.put('far'); FwjLog.go('s1', 'tell'); }
  @IsTest static void never() { Test.startTest(); Test.stopTest(); FwjLog.put('never'); FwjLog.go('s1', 'tell'); }
  @IsTest static void both() { Test.startTest(); Test.stopTest(); FwjLog.put('both'); FwjLog.go('s1', 'tell'); }
  @IsTest static void two() { Test.startTest(); Test.stopTest(); FwjLog.put('two'); FwjLog.go('s1', 'tell'); }
  @IsTest static void change() { Test.startTest(); Test.stopTest(); FwjLog.put('change'); FwjLog.go('s1', 'tell'); }
  @IsTest static void gone() { Test.startTest(); Test.stopTest(); FwjLog.put('gone'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePast() { Test.startTest(); Test.stopTest(); FwjLog.put('pausePast'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pauseFar() { Test.startTest(); Test.stopTest(); FwjLog.put('pauseFar'); FwjLog.go('s1', 'tell'); }
  @IsTest static void listen() { Test.startTest(); Test.stopTest(); FwjLog.put('listen'); FwjLog.go('s1', 'tell'); }
  @IsTest static void heard() { Test.startTest(); Test.stopTest(); FwjLog.put('heard'); FwjLog.go('s1', 'tell'); }
}
