@IsTest private class FwjPreTest {
  @IsTest static void async() { FwjLog.put('async'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void past() { FwjLog.put('past'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void soon() { FwjLog.put('soon'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void far() { FwjLog.put('far'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void never() { FwjLog.put('never'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void both() { FwjLog.put('both'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void two() { FwjLog.put('two'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void change() { FwjLog.put('change'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void gone() { FwjLog.put('gone'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePast() { FwjLog.put('pausePast'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void pauseFar() { FwjLog.put('pauseFar'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void listen() { FwjLog.put('listen'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void heard() { FwjLog.put('heard'); Test.startTest(); FwjLog.go('s1', 'tell'); }
}
