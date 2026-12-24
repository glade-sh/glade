@IsTest private class LjeSelfTest {
  @IsTest static void batchSelfNone() { LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchSelfStop() { Test.startTest(); LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchSelfTenNone() { LjeLog.want = 10; LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchSelfTenStart() { Test.startTest(); LjeLog.want = 10; LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchSelfTenLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.want = 10; LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchSelfTenStop() { Test.startTest(); LjeLog.want = 10; LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchSelfHundredNone() { LjeLog.want = 120; LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); }
  @IsTest static void batchSelfHundredStop() { Test.startTest(); LjeLog.want = 120; LjeLog.plan('b1.finish', 'go b1'); LjeLog.go('b1', 'note'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueBatchSelfTenNone() { LjeLog.want = 10; LjeLog.plan('b1.finish', 'go q1'); LjeLog.plan('b1', 'note'); LjeLog.go('q1', 'go b1'); }
  @IsTest static void queueBatchSelfTenStop() { Test.startTest(); LjeLog.want = 10; LjeLog.plan('b1.finish', 'go q1'); LjeLog.plan('b1', 'note'); LjeLog.go('q1', 'go b1'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueMaxSelfNone() { LjeLog.go('q1', 'note,max q1'); }
  @IsTest static void queueMaxSelfStop() { Test.startTest(); LjeLog.go('q1', 'note,max q1'); Test.stopTest(); LjeLog.phase = 'end'; }
}
