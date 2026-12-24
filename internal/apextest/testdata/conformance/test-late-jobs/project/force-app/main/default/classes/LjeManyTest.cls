@IsTest private class LjeManyTest {
  @IsTest static void schedToManyStop() { Test.startTest(); LjeLog.plan('m2', 'raise'); LjeLog.go('s1', 'go m2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueToManyNone() { LjeLog.plan('m2', 'raise'); LjeLog.go('q1', 'go m2'); }
  @IsTest static void queueToManyLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('m2', 'raise'); LjeLog.go('q1', 'go m2'); }
  @IsTest static void queueToManyStop() { Test.startTest(); LjeLog.plan('m2', 'raise'); LjeLog.go('q1', 'go m2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finishToManyNone() { LjeLog.plan('m2', 'raise'); LjeLog.plan('b1.finish', 'go m2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToManyLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('m2', 'raise'); LjeLog.plan('b1.finish', 'go m2'); LjeLog.go('b1', 'note'); }
  @IsTest static void finishToManyStop() { Test.startTest(); LjeLog.plan('m2', 'raise'); LjeLog.plan('b1.finish', 'go m2'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedToEmptyStop() { Test.startTest(); LjeLog.plan('z2.finish', 'raise'); LjeLog.go('s1', 'go z2'); Test.stopTest(); LjeLog.phase = 'end'; }
}
