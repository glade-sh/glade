@IsTest private class LjeChainBTest {
  @IsTest static void batchToQueueNone() { LjeLog.plan('q2', 'raise'); LjeLog.go('b1', 'go q2'); }
  @IsTest static void batchToQueueStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.go('b1', 'go q2'); }
  @IsTest static void batchToQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.go('b1', 'go q2'); }
  @IsTest static void batchToQueueStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.go('b1', 'go q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchToFutureNone() { LjeLog.plan('f2', 'raise'); LjeLog.go('b1', 'go f2'); }
  @IsTest static void batchToFutureStart() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('b1', 'go f2'); }
  @IsTest static void batchToFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('f2', 'raise'); LjeLog.go('b1', 'go f2'); }
  @IsTest static void batchToFutureStop() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('b1', 'go f2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchToBatchNone() { LjeLog.plan('b2', 'raise'); LjeLog.go('b1', 'go b2'); }
  @IsTest static void batchToBatchStart() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.go('b1', 'go b2'); }
  @IsTest static void batchToBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('b2', 'raise'); LjeLog.go('b1', 'go b2'); }
  @IsTest static void batchToBatchStop() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.go('b1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchToSchedNone() { LjeLog.plan('s2', 'raise'); LjeLog.go('b1', 'go s2'); }
  @IsTest static void batchToSchedStart() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.go('b1', 'go s2'); }
  @IsTest static void batchToSchedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('s2', 'raise'); LjeLog.go('b1', 'go s2'); }
  @IsTest static void batchToSchedStop() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.go('b1', 'go s2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchToScheduleBatchNone() { LjeLog.plan('t2', 'raise'); LjeLog.go('b1', 'go t2'); }
  @IsTest static void batchToScheduleBatchStart() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.go('b1', 'go t2'); }
  @IsTest static void batchToScheduleBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('t2', 'raise'); LjeLog.go('b1', 'go t2'); }
  @IsTest static void batchToScheduleBatchStop() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.go('b1', 'go t2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedToQueueNone() { LjeLog.plan('q2', 'raise'); LjeLog.go('s1', 'go q2'); }
  @IsTest static void schedToQueueStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.go('s1', 'go q2'); }
  @IsTest static void schedToQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.go('s1', 'go q2'); }
  @IsTest static void schedToQueueStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.go('s1', 'go q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedToFutureNone() { LjeLog.plan('f2', 'raise'); LjeLog.go('s1', 'go f2'); }
  @IsTest static void schedToFutureStart() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('s1', 'go f2'); }
  @IsTest static void schedToFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('f2', 'raise'); LjeLog.go('s1', 'go f2'); }
  @IsTest static void schedToFutureStop() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('s1', 'go f2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedToBatchNone() { LjeLog.plan('b2', 'raise'); LjeLog.go('s1', 'go b2'); }
  @IsTest static void schedToBatchStart() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.go('s1', 'go b2'); }
  @IsTest static void schedToBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('b2', 'raise'); LjeLog.go('s1', 'go b2'); }
  @IsTest static void schedToBatchStop() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.go('s1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedToSchedNone() { LjeLog.plan('s2', 'raise'); LjeLog.go('s1', 'go s2'); }
  @IsTest static void schedToSchedStart() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.go('s1', 'go s2'); }
  @IsTest static void schedToSchedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('s2', 'raise'); LjeLog.go('s1', 'go s2'); }
  @IsTest static void schedToSchedStop() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.go('s1', 'go s2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedToScheduleBatchNone() { LjeLog.plan('t2', 'raise'); LjeLog.go('s1', 'go t2'); }
  @IsTest static void schedToScheduleBatchStart() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.go('s1', 'go t2'); }
  @IsTest static void schedToScheduleBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('t2', 'raise'); LjeLog.go('s1', 'go t2'); }
  @IsTest static void schedToScheduleBatchStop() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.go('s1', 'go t2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finishToQueueNone() { LjeLog.plan('q2', 'raise'); LjeLog.plan('b1.finish', 'go q2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToQueueStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('b1.finish', 'go q2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.plan('b1.finish', 'go q2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToQueueStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('b1.finish', 'go q2'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finishToFutureNone() { LjeLog.plan('f2', 'raise'); LjeLog.plan('b1.finish', 'go f2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToFutureStart() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.plan('b1.finish', 'go f2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('f2', 'raise'); LjeLog.plan('b1.finish', 'go f2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToFutureStop() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.plan('b1.finish', 'go f2'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finishToBatchNone() { LjeLog.plan('b2', 'raise'); LjeLog.plan('b1.finish', 'go b2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToBatchStart() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.plan('b1.finish', 'go b2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('b2', 'raise'); LjeLog.plan('b1.finish', 'go b2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToBatchStop() { Test.startTest(); LjeLog.plan('b2', 'raise'); LjeLog.plan('b1.finish', 'go b2'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finishToSchedNone() { LjeLog.plan('s2', 'raise'); LjeLog.plan('b1.finish', 'go s2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToSchedStart() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.plan('b1.finish', 'go s2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToSchedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('s2', 'raise'); LjeLog.plan('b1.finish', 'go s2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToSchedStop() { Test.startTest(); LjeLog.plan('s2', 'raise'); LjeLog.plan('b1.finish', 'go s2'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finishToScheduleBatchNone() { LjeLog.plan('t2', 'raise'); LjeLog.plan('b1.finish', 'go t2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToScheduleBatchStart() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.plan('b1.finish', 'go t2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToScheduleBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('t2', 'raise'); LjeLog.plan('b1.finish', 'go t2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToScheduleBatchStop() { Test.startTest(); LjeLog.plan('t2', 'raise'); LjeLog.plan('b1.finish', 'go t2'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
}
