@IsTest private class LjeFaultTest {
  @IsTest static void faultRaiseNone() { LjeLog.plan('y1', 'raise'); LjeLog.go('r1', 'raise'); }
  @IsTest static void faultQueueNone() { LjeLog.plan('q2', 'raise'); LjeLog.plan('y1', 'note,go q2'); LjeLog.go('r1', 'raise'); }
  @IsTest static void faultRaiseStart() { Test.startTest(); LjeLog.plan('y1', 'raise'); LjeLog.go('r1', 'raise'); }
  @IsTest static void faultQueueStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('y1', 'note,go q2'); LjeLog.go('r1', 'raise'); }
  @IsTest static void faultRaiseLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('y1', 'raise'); LjeLog.go('r1', 'raise'); }
  @IsTest static void faultQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.plan('y1', 'note,go q2'); LjeLog.go('r1', 'raise'); }
  @IsTest static void faultRaiseStop() { Test.startTest(); LjeLog.plan('y1', 'raise'); LjeLog.go('r1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void faultQueueStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('y1', 'note,go q2'); LjeLog.go('r1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void faultRaiseCaught() { Test.startTest(); LjeLog.plan('y1', 'raise'); LjeLog.go('r1', 'raise'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void faultQueueCaught() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('y1', 'note,go q2'); LjeLog.go('r1', 'raise'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void faultSeen() { Test.startTest(); LjeLog.plan('y1', 'note'); LjeLog.go('r1', 'raise'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } System.assert(false, String.join(LjeLog.seen, '/')); }
}
