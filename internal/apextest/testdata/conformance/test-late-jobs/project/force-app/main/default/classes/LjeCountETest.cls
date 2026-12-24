@IsTest private class LjeCountETest {
  @IsTest static void across120() { LjeLog.want = 120; Test.startTest(); for (Integer i = 0; i < 40; i++) { LjeLog.go('q' + i, 'save'); } Test.stopTest(); LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
  @IsTest static void across121() { LjeLog.want = 121; Test.startTest(); for (Integer i = 0; i < 40; i++) { LjeLog.go('q' + i, 'save'); } Test.stopTest(); LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
}
