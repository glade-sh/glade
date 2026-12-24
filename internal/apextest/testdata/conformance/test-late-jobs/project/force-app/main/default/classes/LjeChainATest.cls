@IsTest private class LjeChainATest {
  @IsTest static void queueToQueueNone() { LjeLog.plan('q2', 'raise'); LjeLog.go('q1', 'go q2'); }
  @IsTest static void queueToQueueStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.go('q1', 'go q2'); }
  @IsTest static void queueToQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.go('q1', 'go q2'); }
  @IsTest static void queueToQueueStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.go('q1', 'go q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueToFutureNone() { LjeLog.plan('f2', 'raise'); LjeLog.go('q1', 'go f2'); }
  @IsTest static void queueToFutureStart() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('q1', 'go f2'); }
  @IsTest static void queueToFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('f2', 'raise'); LjeLog.go('q1', 'go f2'); }
  @IsTest static void queueToFutureStop() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('q1', 'go f2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueToBatchNone() { LjeLog.plan('b2', 'raise'); LjeLog.go('q1', 'go b2'); }
  @IsTest static void queueToBatchStart() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.go('q1', 'go b2'); }
  @IsTest static void queueToBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('b2', 'raise'); LjeLog.go('q1', 'go b2'); }
  @IsTest static void queueToBatchStop() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.go('q1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueToSchedNone() { LjeLog.plan('s2', 'raise'); LjeLog.go('q1', 'go s2'); }
  @IsTest static void queueToSchedStart() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.go('q1', 'go s2'); }
  @IsTest static void queueToSchedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('s2', 'raise'); LjeLog.go('q1', 'go s2'); }
  @IsTest static void queueToSchedStop() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.go('q1', 'go s2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueToScheduleBatchNone() { LjeLog.plan('t2', 'raise'); LjeLog.go('q1', 'go t2'); }
  @IsTest static void queueToScheduleBatchStart() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.go('q1', 'go t2'); }
  @IsTest static void queueToScheduleBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('t2', 'raise'); LjeLog.go('q1', 'go t2'); }
  @IsTest static void queueToScheduleBatchStop() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.go('q1', 'go t2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void futureToQueueNone() { LjeLog.plan('q2', 'raise'); LjeLog.go('f1', 'go q2'); }
  @IsTest static void futureToQueueStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.go('f1', 'go q2'); }
  @IsTest static void futureToQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.go('f1', 'go q2'); }
  @IsTest static void futureToQueueStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.go('f1', 'go q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void futureToFutureNone() { LjeLog.plan('f2', 'raise'); LjeLog.go('f1', 'go f2'); }
  @IsTest static void futureToFutureStart() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('f1', 'go f2'); }
  @IsTest static void futureToFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('f2', 'raise'); LjeLog.go('f1', 'go f2'); }
  @IsTest static void futureToFutureStop() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('f1', 'go f2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void futureToBatchNone() { LjeLog.plan('b2', 'raise'); LjeLog.go('f1', 'go b2'); }
  @IsTest static void futureToBatchStart() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.go('f1', 'go b2'); }
  @IsTest static void futureToBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('b2', 'raise'); LjeLog.go('f1', 'go b2'); }
  @IsTest static void futureToBatchStop() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.go('f1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void futureToSchedNone() { LjeLog.plan('s2', 'raise'); LjeLog.go('f1', 'go s2'); }
  @IsTest static void futureToSchedStart() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.go('f1', 'go s2'); }
  @IsTest static void futureToSchedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('s2', 'raise'); LjeLog.go('f1', 'go s2'); }
  @IsTest static void futureToSchedStop() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.go('f1', 'go s2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void futureToScheduleBatchNone() { LjeLog.plan('t2', 'raise'); LjeLog.go('f1', 'go t2'); }
  @IsTest static void futureToScheduleBatchStart() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.go('f1', 'go t2'); }
  @IsTest static void futureToScheduleBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('t2', 'raise'); LjeLog.go('f1', 'go t2'); }
  @IsTest static void futureToScheduleBatchStop() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.go('f1', 'go t2'); Test.stopTest(); LjeLog.phase = 'end'; }
}
