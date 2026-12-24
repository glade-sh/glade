@IsTest private class LjeCountBTest {
  @IsTest static void mixed100() { LjeLog.want = 100; LjeLog.plan('b1.finish', 'go q1'); LjeLog.plan('b1', 'note'); LjeLog.go('q1', 'go b1'); }
  @IsTest static void mixed101() { LjeLog.want = 101; LjeLog.plan('b1.finish', 'go q1'); LjeLog.plan('b1', 'note'); LjeLog.go('q1', 'go b1'); }
}
