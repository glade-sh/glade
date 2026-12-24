@IsTest private class LjeStopOrderTest {
  @IsTest static void delayStop() { Test.startTest(); LjeLog.want = 2; LjeLog.go('d1', 'note'); LjeLog.go('q1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void delayFutureStop() { Test.startTest(); LjeLog.want = 2; LjeLog.go('d1', 'note'); LjeLog.go('f1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchDelayNone() { LjeLog.want = 4; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('d1', 'note'); }
  @IsTest static void batchDelayStop() { Test.startTest(); LjeLog.want = 4; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('d1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueDelayQueueNone() { LjeLog.want = 3; LjeLog.go('q1', 'note'); LjeLog.go('d1', 'note'); LjeLog.go('q2', 'note'); }
  @IsTest static void queueDelayQueueStop() { Test.startTest(); LjeLog.want = 3; LjeLog.go('q1', 'note'); LjeLog.go('d1', 'note'); LjeLog.go('q2', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedBefore() { LjeLog.want = 3; LjeLog.go('s1', 'note'); Test.startTest(); LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); Test.stopTest(); }
  @IsTest static void schedBetween() { LjeLog.want = 3; LjeLog.go('q1', 'note'); LjeLog.go('s1', 'note'); Test.startTest(); LjeLog.go('f1', 'note'); Test.stopTest(); }
}
