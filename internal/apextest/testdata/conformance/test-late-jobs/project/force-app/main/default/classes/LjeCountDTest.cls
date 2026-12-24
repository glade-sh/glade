@IsTest private class LjeCountDTest {
  @IsTest static void futures120() { LjeLog.want = 120; for (Integer i = 0; i < 40; i++) { LjeLog.go('f' + i, 'save'); } LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
  @IsTest static void futures121() { LjeLog.want = 121; for (Integer i = 0; i < 40; i++) { LjeLog.go('f' + i, 'save'); } LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
}
