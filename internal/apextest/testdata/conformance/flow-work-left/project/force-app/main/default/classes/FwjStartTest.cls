@IsTest private class FwjStartTest {
  @IsTest static void async() { Test.startTest(); FwjLog.put('async'); FwjLog.go('s1', 'tell'); }
  @IsTest static void past() { Test.startTest(); FwjLog.put('past'); FwjLog.go('s1', 'tell'); }
  @IsTest static void soon() { Test.startTest(); FwjLog.put('soon'); FwjLog.go('s1', 'tell'); }
  @IsTest static void far() { Test.startTest(); FwjLog.put('far'); FwjLog.go('s1', 'tell'); }
  @IsTest static void never() { Test.startTest(); FwjLog.put('never'); FwjLog.go('s1', 'tell'); }
  @IsTest static void both() { Test.startTest(); FwjLog.put('both'); FwjLog.go('s1', 'tell'); }
  @IsTest static void two() { Test.startTest(); FwjLog.put('two'); FwjLog.go('s1', 'tell'); }
  @IsTest static void change() { Test.startTest(); FwjLog.put('change'); FwjLog.go('s1', 'tell'); }
  @IsTest static void gone() { Test.startTest(); FwjLog.put('gone'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePast() { Test.startTest(); FwjLog.put('pausePast'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pauseFar() { Test.startTest(); FwjLog.put('pauseFar'); FwjLog.go('s1', 'tell'); }
  @IsTest static void listen() { Test.startTest(); FwjLog.put('listen'); FwjLog.go('s1', 'tell'); }
  @IsTest static void heard() { Test.startTest(); FwjLog.put('heard'); FwjLog.go('s1', 'tell'); }
}
