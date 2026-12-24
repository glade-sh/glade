@IsTest private class LjeOrderTest {
  @IsTest static void sbqfNone() { LjeLog.want = 4; LjeLog.go('s1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); }
  @IsTest static void sbqfStart() { Test.startTest(); LjeLog.want = 4; LjeLog.go('s1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); }
  @IsTest static void sbqfLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 4; LjeLog.go('s1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); }
  @IsTest static void fqbsNone() { LjeLog.want = 4; LjeLog.go('f1', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('s1', 'note'); }
  @IsTest static void fqbsStart() { Test.startTest(); LjeLog.want = 4; LjeLog.go('f1', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('s1', 'note'); }
  @IsTest static void fqbsLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 4; LjeLog.go('f1', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('s1', 'note'); }
  @IsTest static void qfqfNone() { LjeLog.want = 4; LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); LjeLog.go('q2', 'note'); LjeLog.go('f2', 'note'); }
  @IsTest static void qfqfStart() { Test.startTest(); LjeLog.want = 4; LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); LjeLog.go('q2', 'note'); LjeLog.go('f2', 'note'); }
  @IsTest static void qfqfLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 4; LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); LjeLog.go('q2', 'note'); LjeLog.go('f2', 'note'); }
  @IsTest static void batchPhasesNone() { LjeLog.want = 6; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); LjeLog.go('s1', 'note'); }
  @IsTest static void batchPhasesStart() { Test.startTest(); LjeLog.want = 6; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); LjeLog.go('s1', 'note'); }
  @IsTest static void batchPhasesLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 6; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); LjeLog.go('s1', 'note'); }
  @IsTest static void batchesNone() { LjeLog.want = 6; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.plan('b2.start', 'note'); LjeLog.plan('b2.finish', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('b2', 'note'); }
  @IsTest static void batchesStart() { Test.startTest(); LjeLog.want = 6; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.plan('b2.start', 'note'); LjeLog.plan('b2.finish', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('b2', 'note'); }
  @IsTest static void batchesLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 6; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.plan('b2.start', 'note'); LjeLog.plan('b2.finish', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('b2', 'note'); }
  @IsTest static void batchQueueNone() { LjeLog.want = 5; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('q2', 'note'); }
  @IsTest static void batchQueueStart() { Test.startTest(); LjeLog.want = 5; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('q2', 'note'); }
  @IsTest static void batchQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 5; LjeLog.plan('b1.start', 'note'); LjeLog.plan('b1.finish', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('q2', 'note'); }
  @IsTest static void schedsNone() { LjeLog.want = 3; LjeLog.go('s2', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('s1', 'note'); }
  @IsTest static void schedsStart() { Test.startTest(); LjeLog.want = 3; LjeLog.go('s2', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('s1', 'note'); }
  @IsTest static void schedsLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 3; LjeLog.go('s2', 'note'); LjeLog.go('q1', 'note'); LjeLog.go('s1', 'note'); }
  @IsTest static void delayNone() { LjeLog.want = 2; LjeLog.go('d1', 'note'); LjeLog.go('q1', 'note'); }
  @IsTest static void delayStart() { Test.startTest(); LjeLog.want = 2; LjeLog.go('d1', 'note'); LjeLog.go('q1', 'note'); }
  @IsTest static void delayLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 2; LjeLog.go('d1', 'note'); LjeLog.go('q1', 'note'); }
  @IsTest static void delayFutureNone() { LjeLog.want = 2; LjeLog.go('d1', 'note'); LjeLog.go('f1', 'note'); }
  @IsTest static void delayFutureStart() { Test.startTest(); LjeLog.want = 2; LjeLog.go('d1', 'note'); LjeLog.go('f1', 'note'); }
  @IsTest static void delayFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 2; LjeLog.go('d1', 'note'); LjeLog.go('f1', 'note'); }
  @IsTest static void straddleStart() { LjeLog.want = 8; LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('s1', 'note'); Test.startTest(); LjeLog.go('s2', 'note'); LjeLog.go('b2', 'note'); LjeLog.go('q2', 'note'); LjeLog.go('f2', 'note'); }
  @IsTest static void straddleSmall() { LjeLog.want = 2; LjeLog.go('q1', 'note'); Test.startTest(); LjeLog.go('f1', 'note'); }
  @IsTest static void straddleStop() { LjeLog.want = 8; Test.startTest(); LjeLog.go('q1', 'note'); LjeLog.go('f1', 'note'); LjeLog.go('b1', 'note'); LjeLog.go('s1', 'note'); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s2', 'note'); LjeLog.go('b2', 'note'); LjeLog.go('q2', 'note'); LjeLog.go('f2', 'note'); }
  @IsTest static void straddleAll() { LjeLog.want = 6; LjeLog.go('q1', 'note'); LjeLog.go('s1', 'note'); Test.startTest(); LjeLog.go('q2', 'note'); LjeLog.go('f1', 'note'); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s3', 'note'); LjeLog.go('q3', 'note'); }
}
