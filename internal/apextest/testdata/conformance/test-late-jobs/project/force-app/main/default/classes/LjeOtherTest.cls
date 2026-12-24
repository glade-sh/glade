@IsTest private class LjeOtherTest {
  @IsTest static void nestedNone() { insert new Account(Name = 'body'); LjeLog.plan('n1.finish', 'tell'); LjeLog.go('n1', 'raise'); }
  @IsTest static void nestedStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('n1.finish', 'tell'); LjeLog.go('n1', 'raise'); }
  @IsTest static void nestedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('n1.finish', 'tell'); LjeLog.go('n1', 'raise'); }
  @IsTest static void nestedPre() { insert new Account(Name = 'body'); LjeLog.plan('n1.finish', 'tell'); LjeLog.go('n1', 'raise'); Test.startTest(); }
  @IsTest static void nestedStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('n1.finish', 'tell'); LjeLog.go('n1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void scheduleBatchNone() { insert new Account(Name = 'body'); LjeLog.plan('t1.finish', 'tell'); LjeLog.go('t1', 'raise'); }
  @IsTest static void scheduleBatchStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('t1.finish', 'tell'); LjeLog.go('t1', 'raise'); }
  @IsTest static void scheduleBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('t1.finish', 'tell'); LjeLog.go('t1', 'raise'); }
  @IsTest static void scheduleBatchPre() { insert new Account(Name = 'body'); LjeLog.plan('t1.finish', 'tell'); LjeLog.go('t1', 'raise'); Test.startTest(); }
  @IsTest static void scheduleBatchStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('t1.finish', 'tell'); LjeLog.go('t1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void scheduleBatchFinishNone() { insert new Account(Name = 'body'); LjeLog.plan('t1.finish', 'tell'); LjeLog.go('t1', 'note'); }
  @IsTest static void scheduleBatchFinishStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('t1.finish', 'tell'); LjeLog.go('t1', 'note'); }
  @IsTest static void scheduleBatchFinishLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('t1.finish', 'tell'); LjeLog.go('t1', 'note'); }
  @IsTest static void scheduleBatchFinishStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('t1.finish', 'tell'); LjeLog.go('t1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void delayedNone() { insert new Account(Name = 'body'); LjeLog.plan('d1.finish', 'tell'); LjeLog.go('d1', 'raise'); }
  @IsTest static void delayedStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('d1.finish', 'tell'); LjeLog.go('d1', 'raise'); }
  @IsTest static void delayedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('d1.finish', 'tell'); LjeLog.go('d1', 'raise'); }
  @IsTest static void delayedPre() { insert new Account(Name = 'body'); LjeLog.plan('d1.finish', 'tell'); LjeLog.go('d1', 'raise'); Test.startTest(); }
  @IsTest static void delayedStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('d1.finish', 'tell'); LjeLog.go('d1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void locatorNone() { insert new Account(Name = 'body'); LjeLog.plan('l1.finish', 'tell'); LjeLog.go('l1', 'raise'); }
  @IsTest static void locatorStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('l1.finish', 'tell'); LjeLog.go('l1', 'raise'); }
  @IsTest static void locatorLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('l1.finish', 'tell'); LjeLog.go('l1', 'raise'); }
  @IsTest static void locatorPre() { insert new Account(Name = 'body'); LjeLog.plan('l1.finish', 'tell'); LjeLog.go('l1', 'raise'); Test.startTest(); }
  @IsTest static void locatorStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('l1.finish', 'tell'); LjeLog.go('l1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void locatorFinishNone() { insert new Account(Name = 'body'); LjeLog.plan('l1.finish', 'tell'); LjeLog.go('l1', 'note'); }
  @IsTest static void locatorFinishStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('l1.finish', 'tell'); LjeLog.go('l1', 'note'); }
  @IsTest static void locatorFinishLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('l1.finish', 'tell'); LjeLog.go('l1', 'note'); }
  @IsTest static void locatorFinishStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('l1.finish', 'tell'); LjeLog.go('l1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void manyNone() { insert new Account(Name = 'body'); LjeLog.plan('m1.finish', 'tell'); LjeLog.go('m1', 'raise'); }
  @IsTest static void manyStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('m1.finish', 'tell'); LjeLog.go('m1', 'raise'); }
  @IsTest static void manyLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('m1.finish', 'tell'); LjeLog.go('m1', 'raise'); }
  @IsTest static void manyPre() { insert new Account(Name = 'body'); LjeLog.plan('m1.finish', 'tell'); LjeLog.go('m1', 'raise'); Test.startTest(); }
  @IsTest static void manyStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('m1.finish', 'tell'); LjeLog.go('m1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void manyFinishNone() { insert new Account(Name = 'body'); LjeLog.plan('m1.finish', 'tell'); LjeLog.go('m1', 'note'); }
  @IsTest static void manyFinishStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('m1.finish', 'tell'); LjeLog.go('m1', 'note'); }
  @IsTest static void manyFinishLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('m1.finish', 'tell'); LjeLog.go('m1', 'note'); }
  @IsTest static void manyFinishStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('m1.finish', 'tell'); LjeLog.go('m1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void emptyNone() { insert new Account(Name = 'body'); LjeLog.plan('z1.finish', 'tell'); LjeLog.go('z1', 'raise'); }
  @IsTest static void emptyStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('z1.finish', 'tell'); LjeLog.go('z1', 'raise'); }
  @IsTest static void emptyLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('z1.finish', 'tell'); LjeLog.go('z1', 'raise'); }
  @IsTest static void emptyPre() { insert new Account(Name = 'body'); LjeLog.plan('z1.finish', 'tell'); LjeLog.go('z1', 'raise'); Test.startTest(); }
  @IsTest static void emptyStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('z1.finish', 'tell'); LjeLog.go('z1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void emptyFinishNone() { insert new Account(Name = 'body'); LjeLog.plan('z1.finish', 'tell'); LjeLog.go('z1', 'note'); }
  @IsTest static void emptyFinishStart() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('z1.finish', 'tell'); LjeLog.go('z1', 'note'); }
  @IsTest static void emptyFinishLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; insert new Account(Name = 'body'); LjeLog.plan('z1.finish', 'tell'); LjeLog.go('z1', 'note'); }
  @IsTest static void emptyFinishStop() { Test.startTest(); insert new Account(Name = 'body'); LjeLog.plan('z1.finish', 'tell'); LjeLog.go('z1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void abortedNone() { LjeLog.go('s1', 'raise'); System.abortJob(LjeLog.lastCron); }
  @IsTest static void abortedStart() { Test.startTest(); LjeLog.go('s1', 'raise'); System.abortJob(LjeLog.lastCron); }
  @IsTest static void abortedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'raise'); System.abortJob(LjeLog.lastCron); }
  @IsTest static void abortedStop() { Test.startTest(); LjeLog.go('s1', 'raise'); System.abortJob(LjeLog.lastCron); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void secondsAheadNone() { LjeLog.plan('s1', 'raise'); Datetime at = Datetime.now().addMinutes(3); System.schedule('lje soon', at.format('s m H d M \'?\' yyyy'), new LjeSched('s1')); }
  @IsTest static void secondsAheadStart() { Test.startTest(); LjeLog.plan('s1', 'raise'); Datetime at = Datetime.now().addMinutes(3); System.schedule('lje soon', at.format('s m H d M \'?\' yyyy'), new LjeSched('s1')); }
  @IsTest static void secondsAheadLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('s1', 'raise'); Datetime at = Datetime.now().addMinutes(3); System.schedule('lje soon', at.format('s m H d M \'?\' yyyy'), new LjeSched('s1')); }
  @IsTest static void secondsAheadStop() { Test.startTest(); LjeLog.plan('s1', 'raise'); Datetime at = Datetime.now().addMinutes(3); System.schedule('lje soon', at.format('s m H d M \'?\' yyyy'), new LjeSched('s1')); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void everyHourNone() { LjeLog.plan('s1', 'note,tell'); System.schedule('lje hour', '0 0 * * * ?', new LjeSched('s1')); }
  @IsTest static void everyHourStart() { Test.startTest(); LjeLog.plan('s1', 'note,tell'); System.schedule('lje hour', '0 0 * * * ?', new LjeSched('s1')); }
  @IsTest static void everyHourLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('s1', 'note,tell'); System.schedule('lje hour', '0 0 * * * ?', new LjeSched('s1')); }
  @IsTest static void everyHourStop() { Test.startTest(); LjeLog.plan('s1', 'note,tell'); System.schedule('lje hour', '0 0 * * * ?', new LjeSched('s1')); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void callQueueNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('c1', 'call,tell'); }
  @IsTest static void callQueueStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('c1', 'call,tell'); }
  @IsTest static void callQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('c1', 'call,tell'); }
  @IsTest static void callQueueStop() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('c1', 'call,tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void callQueueDmlNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('c1', 'call,tell'); }
  @IsTest static void callQueueDmlStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('c1', 'call,tell'); }
  @IsTest static void callQueueDmlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('c1', 'call,tell'); }
  @IsTest static void callFutureNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('g1', 'call,tell'); }
  @IsTest static void callFutureStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('g1', 'call,tell'); }
  @IsTest static void callFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('g1', 'call,tell'); }
  @IsTest static void callFutureStop() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('g1', 'call,tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void callFutureDmlNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('g1', 'call,tell'); }
  @IsTest static void callFutureDmlStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('g1', 'call,tell'); }
  @IsTest static void callFutureDmlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('g1', 'call,tell'); }
  @IsTest static void callBatchNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('k1', 'call,tell'); }
  @IsTest static void callBatchStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('k1', 'call,tell'); }
  @IsTest static void callBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('k1', 'call,tell'); }
  @IsTest static void callBatchStop() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('k1', 'call,tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void callBatchDmlNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('k1', 'call,tell'); }
  @IsTest static void callBatchDmlStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('k1', 'call,tell'); }
  @IsTest static void callBatchDmlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('k1', 'call,tell'); }
  @IsTest static void callPlainNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('q1', 'call,tell'); }
  @IsTest static void callPlainStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('q1', 'call,tell'); }
  @IsTest static void callPlainLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('q1', 'call,tell'); }
  @IsTest static void callPlainStop() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('q1', 'call,tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void callPlainDmlNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('q1', 'call,tell'); }
  @IsTest static void callPlainDmlStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('q1', 'call,tell'); }
  @IsTest static void callPlainDmlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('q1', 'call,tell'); }
  @IsTest static void callSchedNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('s1', 'call,tell'); }
  @IsTest static void callSchedStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('s1', 'call,tell'); }
  @IsTest static void callSchedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('s1', 'call,tell'); }
  @IsTest static void callSchedStop() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); LjeLog.go('s1', 'call,tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void callSchedDmlNone() { Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('s1', 'call,tell'); }
  @IsTest static void callSchedDmlStart() { Test.startTest(); Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('s1', 'call,tell'); }
  @IsTest static void callSchedDmlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.setMock(HttpCalloutMock.class, new LjeMock()); insert new Account(Name = 'body'); LjeLog.go('s1', 'call,tell'); }
  @IsTest static void callNoMockNone() { LjeLog.go('c1', 'call,tell'); }
  @IsTest static void callNoMockStart() { Test.startTest(); LjeLog.go('c1', 'call,tell'); }
  @IsTest static void callNoMockLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('c1', 'call,tell'); }
}
