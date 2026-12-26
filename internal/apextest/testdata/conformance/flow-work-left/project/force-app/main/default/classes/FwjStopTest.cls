@IsTest private class FwjStopTest {
  @IsTest static void async() { Test.startTest(); FwjLog.put('async'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void asyncBefore() { FwjLog.put('async'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void past() { Test.startTest(); FwjLog.put('past'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pastBefore() { FwjLog.put('past'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void soon() { Test.startTest(); FwjLog.put('soon'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void soonBefore() { FwjLog.put('soon'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void far() { Test.startTest(); FwjLog.put('far'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void farBefore() { FwjLog.put('far'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void never() { Test.startTest(); FwjLog.put('never'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void neverBefore() { FwjLog.put('never'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void both() { Test.startTest(); FwjLog.put('both'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void bothBefore() { FwjLog.put('both'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void two() { Test.startTest(); FwjLog.put('two'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void twoBefore() { FwjLog.put('two'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void change() { Test.startTest(); FwjLog.put('change'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void changeBefore() { FwjLog.put('change'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void gone() { Test.startTest(); FwjLog.put('gone'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void goneBefore() { FwjLog.put('gone'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pausePast() { Test.startTest(); FwjLog.put('pausePast'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pausePastBefore() { FwjLog.put('pausePast'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pauseFar() { Test.startTest(); FwjLog.put('pauseFar'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void pauseFarBefore() { FwjLog.put('pauseFar'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void listen() { Test.startTest(); FwjLog.put('listen'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void listenBefore() { FwjLog.put('listen'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void heard() { Test.startTest(); FwjLog.put('heard'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void heardBefore() { FwjLog.put('heard'); Test.startTest(); FwjLog.stop(); FwjLog.tell(); }
}
