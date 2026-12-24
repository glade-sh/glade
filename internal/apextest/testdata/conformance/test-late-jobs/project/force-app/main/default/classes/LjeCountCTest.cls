@IsTest private class LjeCountCTest {
  @IsTest static void queues120() { LjeLog.want = 120; for (Integer i = 0; i < 40; i++) { LjeLog.go('q' + i, 'save'); } LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
  @IsTest static void queues121() { LjeLog.want = 121; for (Integer i = 0; i < 40; i++) { LjeLog.go('q' + i, 'save'); } LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
}
