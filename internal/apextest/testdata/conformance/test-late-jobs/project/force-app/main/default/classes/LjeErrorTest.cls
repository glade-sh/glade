@IsTest private class LjeErrorTest {
  @IsTest static void queueRaiseNone() { LjeLog.go('q1', 'raise'); }
  @IsTest static void queueRaiseStart() { Test.startTest(); LjeLog.go('q1', 'raise'); }
  @IsTest static void queueRaiseLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'raise'); }
  @IsTest static void queueRaisePre() { LjeLog.go('q1', 'raise'); Test.startTest(); }
  @IsTest static void queueAssertNone() { LjeLog.go('q1', 'assert'); }
  @IsTest static void queueAssertStart() { Test.startTest(); LjeLog.go('q1', 'assert'); }
  @IsTest static void queueAssertLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'assert'); }
  @IsTest static void queueEqualsNone() { LjeLog.go('q1', 'equals'); }
  @IsTest static void queueEqualsStart() { Test.startTest(); LjeLog.go('q1', 'equals'); }
  @IsTest static void queueEqualsLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'equals'); }
  @IsTest static void queueNullNone() { LjeLog.go('q1', 'null'); }
  @IsTest static void queueNullStart() { Test.startTest(); LjeLog.go('q1', 'null'); }
  @IsTest static void queueNullLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'null'); }
  @IsTest static void queueBaddmlNone() { LjeLog.go('q1', 'baddml'); }
  @IsTest static void queueBaddmlStart() { Test.startTest(); LjeLog.go('q1', 'baddml'); }
  @IsTest static void queueBaddmlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'baddml'); }
  @IsTest static void queueSoqlNone() { LjeLog.go('q1', 'soql'); }
  @IsTest static void queueSoqlStart() { Test.startTest(); LjeLog.go('q1', 'soql'); }
  @IsTest static void queueSoqlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'soql'); }
  @IsTest static void futureRaiseNone() { LjeLog.go('f1', 'raise'); }
  @IsTest static void futureRaiseStart() { Test.startTest(); LjeLog.go('f1', 'raise'); }
  @IsTest static void futureRaiseLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('f1', 'raise'); }
  @IsTest static void futureRaisePre() { LjeLog.go('f1', 'raise'); Test.startTest(); }
  @IsTest static void futureAssertNone() { LjeLog.go('f1', 'assert'); }
  @IsTest static void futureAssertStart() { Test.startTest(); LjeLog.go('f1', 'assert'); }
  @IsTest static void futureAssertLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('f1', 'assert'); }
  @IsTest static void futureEqualsNone() { LjeLog.go('f1', 'equals'); }
  @IsTest static void futureEqualsStart() { Test.startTest(); LjeLog.go('f1', 'equals'); }
  @IsTest static void futureEqualsLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('f1', 'equals'); }
  @IsTest static void futureNullNone() { LjeLog.go('f1', 'null'); }
  @IsTest static void futureNullStart() { Test.startTest(); LjeLog.go('f1', 'null'); }
  @IsTest static void futureNullLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('f1', 'null'); }
  @IsTest static void futureBaddmlNone() { LjeLog.go('f1', 'baddml'); }
  @IsTest static void futureBaddmlStart() { Test.startTest(); LjeLog.go('f1', 'baddml'); }
  @IsTest static void futureBaddmlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('f1', 'baddml'); }
  @IsTest static void futureSoqlNone() { LjeLog.go('f1', 'soql'); }
  @IsTest static void futureSoqlStart() { Test.startTest(); LjeLog.go('f1', 'soql'); }
  @IsTest static void futureSoqlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('f1', 'soql'); }
  @IsTest static void batchRaiseNone() { LjeLog.go('b1', 'raise'); }
  @IsTest static void batchRaiseStart() { Test.startTest(); LjeLog.go('b1', 'raise'); }
  @IsTest static void batchRaiseLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('b1', 'raise'); }
  @IsTest static void batchRaisePre() { LjeLog.go('b1', 'raise'); Test.startTest(); }
  @IsTest static void batchAssertNone() { LjeLog.go('b1', 'assert'); }
  @IsTest static void batchAssertStart() { Test.startTest(); LjeLog.go('b1', 'assert'); }
  @IsTest static void batchAssertLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('b1', 'assert'); }
  @IsTest static void batchEqualsNone() { LjeLog.go('b1', 'equals'); }
  @IsTest static void batchEqualsStart() { Test.startTest(); LjeLog.go('b1', 'equals'); }
  @IsTest static void batchEqualsLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('b1', 'equals'); }
  @IsTest static void batchNullNone() { LjeLog.go('b1', 'null'); }
  @IsTest static void batchNullStart() { Test.startTest(); LjeLog.go('b1', 'null'); }
  @IsTest static void batchNullLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('b1', 'null'); }
  @IsTest static void batchBaddmlNone() { LjeLog.go('b1', 'baddml'); }
  @IsTest static void batchBaddmlStart() { Test.startTest(); LjeLog.go('b1', 'baddml'); }
  @IsTest static void batchBaddmlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('b1', 'baddml'); }
  @IsTest static void batchSoqlNone() { LjeLog.go('b1', 'soql'); }
  @IsTest static void batchSoqlStart() { Test.startTest(); LjeLog.go('b1', 'soql'); }
  @IsTest static void batchSoqlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('b1', 'soql'); }
  @IsTest static void schedRaiseNone() { LjeLog.go('s1', 'raise'); }
  @IsTest static void schedRaiseStart() { Test.startTest(); LjeLog.go('s1', 'raise'); }
  @IsTest static void schedRaiseLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'raise'); }
  @IsTest static void schedRaisePre() { LjeLog.go('s1', 'raise'); Test.startTest(); }
  @IsTest static void schedAssertNone() { LjeLog.go('s1', 'assert'); }
  @IsTest static void schedAssertStart() { Test.startTest(); LjeLog.go('s1', 'assert'); }
  @IsTest static void schedAssertLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'assert'); }
  @IsTest static void schedEqualsNone() { LjeLog.go('s1', 'equals'); }
  @IsTest static void schedEqualsStart() { Test.startTest(); LjeLog.go('s1', 'equals'); }
  @IsTest static void schedEqualsLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'equals'); }
  @IsTest static void schedNullNone() { LjeLog.go('s1', 'null'); }
  @IsTest static void schedNullStart() { Test.startTest(); LjeLog.go('s1', 'null'); }
  @IsTest static void schedNullLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'null'); }
  @IsTest static void schedBaddmlNone() { LjeLog.go('s1', 'baddml'); }
  @IsTest static void schedBaddmlStart() { Test.startTest(); LjeLog.go('s1', 'baddml'); }
  @IsTest static void schedBaddmlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'baddml'); }
  @IsTest static void schedSoqlNone() { LjeLog.go('s1', 'soql'); }
  @IsTest static void schedSoqlStart() { Test.startTest(); LjeLog.go('s1', 'soql'); }
  @IsTest static void schedSoqlLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'soql'); }
  @IsTest static void batchStartRaiseNone() { LjeLog.plan('b1.start', 'raise'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchStartRaiseStart() { Test.startTest(); LjeLog.plan('b1.start', 'raise'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchStartRaiseLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('b1.start', 'raise'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchFinishRaiseNone() { LjeLog.plan('b1.finish', 'raise'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchFinishRaiseStart() { Test.startTest(); LjeLog.plan('b1.finish', 'raise'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchFinishRaiseLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('b1.finish', 'raise'); LjeLog.go('b1', 'note'); }
  @IsTest static void twoQueueNone() { LjeLog.go('q1', 'raise'); LjeLog.go('q2', 'raise'); }
  @IsTest static void twoQueueStart() { Test.startTest(); LjeLog.go('q1', 'raise'); LjeLog.go('q2', 'raise'); }
  @IsTest static void twoQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'raise'); LjeLog.go('q2', 'raise'); }
  @IsTest static void twoSchedQueueNone() { LjeLog.go('s1', 'raise'); LjeLog.go('q1', 'raise'); }
  @IsTest static void twoSchedQueueStart() { Test.startTest(); LjeLog.go('s1', 'raise'); LjeLog.go('q1', 'raise'); }
  @IsTest static void twoSchedQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'raise'); LjeLog.go('q1', 'raise'); }
  @IsTest static void twoBatchFutureNone() { LjeLog.go('b1', 'raise'); LjeLog.go('f1', 'raise'); }
  @IsTest static void twoBatchFutureStart() { Test.startTest(); LjeLog.go('b1', 'raise'); LjeLog.go('f1', 'raise'); }
  @IsTest static void twoBatchFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('b1', 'raise'); LjeLog.go('f1', 'raise'); }
  @IsTest static void bodyTooNone() { LjeLog.go('q1', 'raise'); System.assert(false, 'body'); }
  @IsTest static void bodyTooStart() { Test.startTest(); LjeLog.go('q1', 'raise'); System.assert(false, 'body'); }
  @IsTest static void bodyTooLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'raise'); System.assert(false, 'body'); }
  @IsTest static void bodyTooSchedNone() { LjeLog.go('s1', 'raise'); System.assert(false, 'body'); }
  @IsTest static void bodyTooSchedStart() { Test.startTest(); LjeLog.go('s1', 'raise'); System.assert(false, 'body'); }
  @IsTest static void bodyTooSchedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s1', 'raise'); System.assert(false, 'body'); }
  @IsTest static void caughtNone() { LjeLog.go('q1', 'try raise'); }
  @IsTest static void caughtStart() { Test.startTest(); LjeLog.go('q1', 'try raise'); }
  @IsTest static void caughtLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q1', 'try raise'); }
}
