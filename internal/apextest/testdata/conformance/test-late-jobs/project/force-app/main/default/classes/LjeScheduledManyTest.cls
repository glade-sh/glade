@IsTest private class LjeScheduledManyTest {
  @IsTest static void scheduleManyNone() { LjeLog.go('u1', 'raise'); }
  @IsTest static void scheduleManyLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('u1', 'raise'); }
  @IsTest static void scheduleManyStop() { Test.startTest(); LjeLog.go('u1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void finishScheduleManyStop() { Test.startTest(); LjeLog.plan('u2', 'raise'); LjeLog.plan('b1.finish', 'go u2'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
}
