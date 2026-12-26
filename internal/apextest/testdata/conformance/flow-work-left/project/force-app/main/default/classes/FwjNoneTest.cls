@IsTest private class FwjNoneTest {
  @IsTest static void async() { FwjLog.put('async'); FwjLog.go('s1', 'tell'); }
  @IsTest static void past() { FwjLog.put('past'); FwjLog.go('s1', 'tell'); }
  @IsTest static void soon() { FwjLog.put('soon'); FwjLog.go('s1', 'tell'); }
  @IsTest static void far() { FwjLog.put('far'); FwjLog.go('s1', 'tell'); }
  @IsTest static void never() { FwjLog.put('never'); FwjLog.go('s1', 'tell'); }
  @IsTest static void both() { FwjLog.put('both'); FwjLog.go('s1', 'tell'); }
  @IsTest static void two() { FwjLog.put('two'); FwjLog.go('s1', 'tell'); }
  @IsTest static void change() { FwjLog.put('change'); FwjLog.go('s1', 'tell'); }
  @IsTest static void gone() { FwjLog.put('gone'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pausePast() { FwjLog.put('pausePast'); FwjLog.go('s1', 'tell'); }
  @IsTest static void pauseFar() { FwjLog.put('pauseFar'); FwjLog.go('s1', 'tell'); }
  @IsTest static void listen() { FwjLog.put('listen'); FwjLog.go('s1', 'tell'); }
  @IsTest static void heard() { FwjLog.put('heard'); FwjLog.go('s1', 'tell'); }
}
