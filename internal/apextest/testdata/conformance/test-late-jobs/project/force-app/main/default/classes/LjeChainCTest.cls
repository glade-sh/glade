@IsTest private class LjeChainCTest {
  @IsTest static void queueMaxNone() { LjeLog.want = 2; LjeLog.plan('q2', 'note'); LjeLog.go('q1', 'note,max q2'); }
  @IsTest static void queueMaxStart() { Test.startTest(); LjeLog.want = 2; LjeLog.plan('q2', 'note'); LjeLog.go('q1', 'note,max q2'); }
  @IsTest static void queueMaxLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 2; LjeLog.plan('q2', 'note'); LjeLog.go('q1', 'note,max q2'); }
  @IsTest static void queueMaxStop() { Test.startTest(); LjeLog.want = 2; LjeLog.plan('q2', 'note'); LjeLog.go('q1', 'note,max q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedBatchQueueNone() { LjeLog.plan('q3', 'raise'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.plan('b2', 'note'); LjeLog.go('s1', 'go b2'); }
  @IsTest static void schedBatchQueueStart() { Test.startTest(); LjeLog.plan('q3', 'raise'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.plan('b2', 'note'); LjeLog.go('s1', 'go b2'); }
  @IsTest static void schedBatchQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q3', 'raise'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.plan('b2', 'note'); LjeLog.go('s1', 'go b2'); }
  @IsTest static void schedBatchQueueStop() { Test.startTest(); LjeLog.plan('q3', 'raise'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.plan('b2', 'note'); LjeLog.go('s1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueBatchQueueNone() { LjeLog.plan('q3', 'raise'); LjeLog.plan('b2', 'note'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.go('q1', 'go b2'); }
  @IsTest static void queueBatchQueueStart() { Test.startTest(); LjeLog.plan('q3', 'raise'); LjeLog.plan('b2', 'note'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.go('q1', 'go b2'); }
  @IsTest static void queueBatchQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q3', 'raise'); LjeLog.plan('b2', 'note'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.go('q1', 'go b2'); }
  @IsTest static void queueBatchQueueStop() { Test.startTest(); LjeLog.plan('q3', 'raise'); LjeLog.plan('b2', 'note'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.go('q1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finishFinishQueueNone() { LjeLog.plan('q3', 'raise'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.plan('b2', 'note'); LjeLog.plan('b1.finish', 'go b2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishFinishQueueStart() { Test.startTest(); LjeLog.plan('q3', 'raise'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.plan('b2', 'note'); LjeLog.plan('b1.finish', 'go b2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishFinishQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q3', 'raise'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.plan('b2', 'note'); LjeLog.plan('b1.finish', 'go b2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishFinishQueueStop() { Test.startTest(); LjeLog.plan('q3', 'raise'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.plan('b2', 'note'); LjeLog.plan('b1.finish', 'go b2'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedTwoQueuesNone() { LjeLog.plan('q2', 'note'); LjeLog.plan('q3', 'note,tell'); LjeLog.go('s1', 'go q2,go q3'); }
  @IsTest static void schedTwoQueuesStart() { Test.startTest(); LjeLog.plan('q2', 'note'); LjeLog.plan('q3', 'note,tell'); LjeLog.go('s1', 'go q2,go q3'); }
  @IsTest static void schedTwoQueuesLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'note'); LjeLog.plan('q3', 'note,tell'); LjeLog.go('s1', 'go q2,go q3'); }
  @IsTest static void schedTwoQueuesStop() { Test.startTest(); LjeLog.plan('q2', 'note'); LjeLog.plan('q3', 'note,tell'); LjeLog.go('s1', 'go q2,go q3'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueTwoChildrenNone() { LjeLog.plan('q2', 'note'); LjeLog.plan('q3', 'raise'); LjeLog.go('q1', 'try go q2,try go q3,tell'); }
  @IsTest static void queueTwoChildrenStart() { Test.startTest(); LjeLog.plan('q2', 'note'); LjeLog.plan('q3', 'raise'); LjeLog.go('q1', 'try go q2,try go q3,tell'); }
  @IsTest static void queueTwoChildrenLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'note'); LjeLog.plan('q3', 'raise'); LjeLog.go('q1', 'try go q2,try go q3,tell'); }
  @IsTest static void queueTwoChildrenStop() { Test.startTest(); LjeLog.plan('q2', 'note'); LjeLog.plan('q3', 'raise'); LjeLog.go('q1', 'try go q2,try go q3,tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void futureTryFutureNone() { LjeLog.plan('f2', 'raise'); LjeLog.go('f1', 'try go f2,tell'); }
  @IsTest static void futureTryFutureStart() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('f1', 'try go f2,tell'); }
  @IsTest static void futureTryFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('f2', 'raise'); LjeLog.go('f1', 'try go f2,tell'); }
  @IsTest static void futureTryFutureStop() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('f1', 'try go f2,tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchTryFutureNone() { LjeLog.plan('f2', 'raise'); LjeLog.go('b1', 'try go f2,tell'); }
  @IsTest static void batchTryFutureStart() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('b1', 'try go f2,tell'); }
  @IsTest static void batchTryFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('f2', 'raise'); LjeLog.go('b1', 'try go f2,tell'); }
  @IsTest static void batchTryFutureStop() { Test.startTest(); LjeLog.plan('f2', 'raise'); LjeLog.go('b1', 'try go f2,tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finRaiseNone() { LjeLog.plan('x', 'raise'); LjeLog.go('q1', 'fin x'); }
  @IsTest static void finRaiseStart() { Test.startTest(); LjeLog.plan('x', 'raise'); LjeLog.go('q1', 'fin x'); }
  @IsTest static void finRaiseLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('x', 'raise'); LjeLog.go('q1', 'fin x'); }
  @IsTest static void finRaiseStop() { Test.startTest(); LjeLog.plan('x', 'raise'); LjeLog.go('q1', 'fin x'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finTellNone() { LjeLog.plan('x', 'tell'); LjeLog.go('q1', 'fin x,raise'); }
  @IsTest static void finTellStart() { Test.startTest(); LjeLog.plan('x', 'tell'); LjeLog.go('q1', 'fin x,raise'); }
  @IsTest static void finTellLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('x', 'tell'); LjeLog.go('q1', 'fin x,raise'); }
  @IsTest static void finTellStop() { Test.startTest(); LjeLog.plan('x', 'tell'); LjeLog.go('q1', 'fin x,raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finQueueNone() { LjeLog.plan('q2', 'raise'); LjeLog.plan('x', 'go q2'); LjeLog.go('q1', 'fin x'); }
  @IsTest static void finQueueStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('x', 'go q2'); LjeLog.go('q1', 'fin x'); }
  @IsTest static void finQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.plan('x', 'go q2'); LjeLog.go('q1', 'fin x'); }
  @IsTest static void finQueueStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('x', 'go q2'); LjeLog.go('q1', 'fin x'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finRetryNone() { LjeLog.plan('q2', 'tell'); LjeLog.plan('x', 'go q2'); LjeLog.go('q1', 'fin x,null'); }
  @IsTest static void finRetryStart() { Test.startTest(); LjeLog.plan('q2', 'tell'); LjeLog.plan('x', 'go q2'); LjeLog.go('q1', 'fin x,null'); }
  @IsTest static void finRetryLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'tell'); LjeLog.plan('x', 'go q2'); LjeLog.go('q1', 'fin x,null'); }
  @IsTest static void finRetryStop() { Test.startTest(); LjeLog.plan('q2', 'tell'); LjeLog.plan('x', 'go q2'); LjeLog.go('q1', 'fin x,null'); Test.stopTest(); LjeLog.phase = 'end'; }
}
