@IsTest private class FwjEventTest {
  @IsTest static void signalNone() { FwjLog.put('signal'); FwjLog.go('s1', 'tell'); }
  @IsTest static void signalNoneQuiet() { FwjLog.plan('hear flow', 'raise'); FwjLog.put('signal'); }
  @IsTest static void signalNoneQueue() { FwjLog.plan('hear flow', 'q2'); FwjLog.put('signal'); FwjLog.go('s1', 'tell'); }
  @IsTest static void signalNoneDeliver() { FwjLog.put('signal'); Test.getEventBus().deliver(); FwjLog.tell(); }
  @IsTest static void signalStart() { Test.startTest(); FwjLog.put('signal'); FwjLog.go('s1', 'tell'); }
  @IsTest static void signalStartQuiet() { FwjLog.plan('hear flow', 'raise'); Test.startTest(); FwjLog.put('signal'); }
  @IsTest static void signalStartQueue() { FwjLog.plan('hear flow', 'q2'); Test.startTest(); FwjLog.put('signal'); FwjLog.go('s1', 'tell'); }
  @IsTest static void signalStartDeliver() { Test.startTest(); FwjLog.put('signal'); Test.getEventBus().deliver(); FwjLog.tell(); }
  @IsTest static void signalPre() { FwjLog.put('signal'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void signalPreQuiet() { FwjLog.plan('hear flow', 'raise'); FwjLog.put('signal'); Test.startTest(); }
  @IsTest static void signalPreQueue() { FwjLog.plan('hear flow', 'q2'); FwjLog.put('signal'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void signalPreDeliver() { FwjLog.put('signal'); Test.startTest(); Test.getEventBus().deliver(); FwjLog.tell(); }
  @IsTest static void signalLeft() { Test.startTest(); Test.stopTest(); FwjLog.put('signal'); FwjLog.go('s1', 'tell'); }
  @IsTest static void signalLeftQuiet() { FwjLog.plan('hear flow', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('signal'); }
  @IsTest static void signalLeftQueue() { FwjLog.plan('hear flow', 'q2'); Test.startTest(); Test.stopTest(); FwjLog.put('signal'); FwjLog.go('s1', 'tell'); }
  @IsTest static void signalLeftDeliver() { Test.startTest(); Test.stopTest(); FwjLog.put('signal'); Test.getEventBus().deliver(); FwjLog.tell(); }
  @IsTest static void signalStop() { Test.startTest(); FwjLog.put('signal'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void signalStopFail() { FwjLog.plan('hear flow', 'raise'); Test.startTest(); FwjLog.put('signal'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void signalStopQueue() { FwjLog.plan('hear flow', 'q2'); Test.startTest(); FwjLog.put('signal'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void signalInJobLeft() { FwjLog.go('q1', 'put signal'); FwjLog.go('s1', 'tell'); }
  @IsTest static void signalInJobStop() { Test.startTest(); FwjLog.go('q1', 'put signal'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void signalInSchedStop() { Test.startTest(); FwjLog.go('s2', 'put signal'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void quickNone() { FwjLog.put('quick'); FwjLog.go('s1', 'tell'); }
  @IsTest static void quickNoneQuiet() { FwjLog.plan('quick flow', 'raise'); FwjLog.put('quick'); }
  @IsTest static void quickNoneQueue() { FwjLog.plan('quick flow', 'q2'); FwjLog.put('quick'); FwjLog.go('s1', 'tell'); }
  @IsTest static void quickNoneDeliver() { FwjLog.put('quick'); Test.getEventBus().deliver(); FwjLog.tell(); }
  @IsTest static void quickStart() { Test.startTest(); FwjLog.put('quick'); FwjLog.go('s1', 'tell'); }
  @IsTest static void quickStartQuiet() { FwjLog.plan('quick flow', 'raise'); Test.startTest(); FwjLog.put('quick'); }
  @IsTest static void quickStartQueue() { FwjLog.plan('quick flow', 'q2'); Test.startTest(); FwjLog.put('quick'); FwjLog.go('s1', 'tell'); }
  @IsTest static void quickStartDeliver() { Test.startTest(); FwjLog.put('quick'); Test.getEventBus().deliver(); FwjLog.tell(); }
  @IsTest static void quickPre() { FwjLog.put('quick'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void quickPreQuiet() { FwjLog.plan('quick flow', 'raise'); FwjLog.put('quick'); Test.startTest(); }
  @IsTest static void quickPreQueue() { FwjLog.plan('quick flow', 'q2'); FwjLog.put('quick'); Test.startTest(); FwjLog.go('s1', 'tell'); }
  @IsTest static void quickPreDeliver() { FwjLog.put('quick'); Test.startTest(); Test.getEventBus().deliver(); FwjLog.tell(); }
  @IsTest static void quickLeft() { Test.startTest(); Test.stopTest(); FwjLog.put('quick'); FwjLog.go('s1', 'tell'); }
  @IsTest static void quickLeftQuiet() { FwjLog.plan('quick flow', 'raise'); Test.startTest(); Test.stopTest(); FwjLog.put('quick'); }
  @IsTest static void quickLeftQueue() { FwjLog.plan('quick flow', 'q2'); Test.startTest(); Test.stopTest(); FwjLog.put('quick'); FwjLog.go('s1', 'tell'); }
  @IsTest static void quickLeftDeliver() { Test.startTest(); Test.stopTest(); FwjLog.put('quick'); Test.getEventBus().deliver(); FwjLog.tell(); }
  @IsTest static void quickStop() { Test.startTest(); FwjLog.put('quick'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void quickStopFail() { FwjLog.plan('quick flow', 'raise'); Test.startTest(); FwjLog.put('quick'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void quickStopQueue() { FwjLog.plan('quick flow', 'q2'); Test.startTest(); FwjLog.put('quick'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void quickInJobLeft() { FwjLog.go('q1', 'put quick'); FwjLog.go('s1', 'tell'); }
  @IsTest static void quickInJobStop() { Test.startTest(); FwjLog.go('q1', 'put quick'); FwjLog.stop(); FwjLog.tell(); }
  @IsTest static void quickInSchedStop() { Test.startTest(); FwjLog.go('s2', 'put quick'); FwjLog.stop(); FwjLog.tell(); }
}
