@IsTest private class LjeMoreTest {
  @IsTest static void queueBoth() { LjeLog.go('q1', 'raise'); Test.startTest(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void futureBoth() { LjeLog.go('f1', 'raise'); Test.startTest(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchBoth() { LjeLog.go('b1', 'raise'); Test.startTest(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedBoth() { LjeLog.go('s1', 'raise'); Test.startTest(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void scheduleBatchBoth() { LjeLog.go('t1', 'raise'); Test.startTest(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void nestedBoth() { LjeLog.go('n1', 'raise'); Test.startTest(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void delayedBoth() { LjeLog.go('d1', 'raise'); Test.startTest(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueToFutureBoth() { LjeLog.plan('f2', 'raise'); LjeLog.go('q1', 'go f2'); Test.startTest(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedToQueueBoth() { LjeLog.plan('q2', 'raise'); LjeLog.go('s1', 'go q2'); Test.startTest(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void q1Q2Caught() { Test.startTest(); LjeLog.go('q1', 'raise'); LjeLog.go('q2', 'tell'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void f1Q1Caught() { Test.startTest(); LjeLog.go('f1', 'raise'); LjeLog.go('q1', 'tell'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void q1S1Caught() { Test.startTest(); LjeLog.go('q1', 'raise'); LjeLog.go('s1', 'tell'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void b1Q1Caught() { Test.startTest(); LjeLog.go('b1', 'raise'); LjeLog.go('q1', 'tell'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void f1F2Caught() { Test.startTest(); LjeLog.go('f1', 'raise'); LjeLog.go('f2', 'tell'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void s1S2Caught() { Test.startTest(); LjeLog.go('s1', 'raise'); LjeLog.go('s2', 'tell'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void q1B1Caught() { Test.startTest(); LjeLog.go('q1', 'raise'); LjeLog.go('b1', 'tell'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void b1B2Caught() { Test.startTest(); LjeLog.go('b1', 'raise'); LjeLog.go('b2', 'tell'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void f1S1Caught() { Test.startTest(); LjeLog.go('f1', 'raise'); LjeLog.go('s1', 'tell'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void batchFinishCaught() { Test.startTest(); LjeLog.plan('b1.finish', 'tell'); LjeLog.go('b1', 'raise'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void queueEventCaught() { Test.startTest(); LjeLog.plan('q2', 'tell'); LjeLog.plan('e1', 'go q2'); LjeLog.go('q1', 'go e1,raise'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void queueFutureCaught() { Test.startTest(); LjeLog.plan('f2', 'tell'); LjeLog.go('q1', 'go f2,raise'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void queueThenEventLostCaught() { Test.startTest(); LjeLog.plan('q2', 'tell'); LjeLog.go('e1', 'go q2'); LjeLog.go('q1', 'raise'); try { Test.stopTest(); } catch (Exception e) { LjeLog.seen.add('caught'); } LjeLog.phase = 'end'; }
  @IsTest static void schedQueueQ3Stop() { Test.startTest(); LjeLog.plan('q3', 'raise'); LjeLog.plan('q2', 'go q3'); LjeLog.go('s1', 'go q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedQueueF3Stop() { Test.startTest(); LjeLog.plan('f3', 'raise'); LjeLog.plan('q2', 'go f3'); LjeLog.go('s1', 'go q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedQueueB3Stop() { Test.startTest(); LjeLog.plan('b3', 'raise'); LjeLog.plan('q2', 'go b3'); LjeLog.go('s1', 'go q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedQueueS3Stop() { Test.startTest(); LjeLog.plan('s3', 'raise'); LjeLog.plan('q2', 'go s3'); LjeLog.go('s1', 'go q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedBatchQ3Stop() { Test.startTest(); LjeLog.plan('q3', 'raise'); LjeLog.plan('b2', 'note'); LjeLog.plan('b2.finish', 'go q3'); LjeLog.go('s1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedBatchB3Stop() { Test.startTest(); LjeLog.plan('b3', 'raise'); LjeLog.plan('b2', 'note'); LjeLog.plan('b2.finish', 'go b3'); LjeLog.go('s1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedBatchS3Stop() { Test.startTest(); LjeLog.plan('s3', 'raise'); LjeLog.plan('b2', 'note'); LjeLog.plan('b2.finish', 'go s3'); LjeLog.go('s1', 'go b2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedFutureQ3Stop() { Test.startTest(); LjeLog.plan('q3', 'raise'); LjeLog.plan('f2', 'go q3'); LjeLog.go('s1', 'go f2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedFutureS3Stop() { Test.startTest(); LjeLog.plan('s3', 'raise'); LjeLog.plan('f2', 'go s3'); LjeLog.go('s1', 'go f2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void mixLeftover() { LjeLog.want = 6; Test.startTest(); LjeLog.plan('q2', 'note'); LjeLog.plan('f2', 'note'); LjeLog.go('s1', 'go q2,go f2'); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('s3', 'note'); LjeLog.go('b3', 'note'); LjeLog.go('q3', 'note'); LjeLog.go('f3', 'note'); }
  @IsTest static void mixScheduleBatch() { LjeLog.want = 4; Test.startTest(); LjeLog.go('t1', 'note'); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('b3', 'note'); LjeLog.go('q3', 'note'); LjeLog.go('f3', 'note'); }
  @IsTest static void mixScheduleBatchLast() { LjeLog.want = 3; Test.startTest(); LjeLog.plan('b2', 'note'); LjeLog.go('t1', 'note'); LjeLog.go('s1', 'go b2'); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('q3', 'note'); }
  @IsTest static void runAsWindow() { User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { Test.startTest(); LjeLog.go('q1', 'user,tell'); } }
  @IsTest static void runAsWindowSched() { User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { Test.startTest(); LjeLog.go('s1', 'user,tell'); } }
  @IsTest static void deliverQueueNone() { LjeLog.plan('q1', 'raise'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverQueueStart() { Test.startTest(); LjeLog.plan('q1', 'raise'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q1', 'raise'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverQueueStop() { Test.startTest(); LjeLog.plan('q1', 'raise'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void deliverFutureNone() { LjeLog.plan('f1', 'raise'); LjeLog.go('e1', 'go f1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverFutureStart() { Test.startTest(); LjeLog.plan('f1', 'raise'); LjeLog.go('e1', 'go f1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('f1', 'raise'); LjeLog.go('e1', 'go f1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverFutureStop() { Test.startTest(); LjeLog.plan('f1', 'raise'); LjeLog.go('e1', 'go f1'); Test.getEventBus().deliver(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void deliverBatchNone() { LjeLog.plan('b1', 'raise'); LjeLog.go('e1', 'go b1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverBatchStart() { Test.startTest(); LjeLog.plan('b1', 'raise'); LjeLog.go('e1', 'go b1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('b1', 'raise'); LjeLog.go('e1', 'go b1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverBatchStop() { Test.startTest(); LjeLog.plan('b1', 'raise'); LjeLog.go('e1', 'go b1'); Test.getEventBus().deliver(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void deliverSchedNone() { LjeLog.plan('s1', 'raise'); LjeLog.go('e1', 'go s1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverSchedStart() { Test.startTest(); LjeLog.plan('s1', 'raise'); LjeLog.go('e1', 'go s1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverSchedLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('s1', 'raise'); LjeLog.go('e1', 'go s1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverSchedStop() { Test.startTest(); LjeLog.plan('s1', 'raise'); LjeLog.go('e1', 'go s1'); Test.getEventBus().deliver(); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void deliverThenQueueNone() { LjeLog.go('e1', 'note'); Test.getEventBus().deliver(); LjeLog.go('q1', 'tell'); }
  @IsTest static void deliverThenQueueStart() { Test.startTest(); LjeLog.go('e1', 'note'); Test.getEventBus().deliver(); LjeLog.go('q1', 'tell'); }
  @IsTest static void deliverThenQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('e1', 'note'); Test.getEventBus().deliver(); LjeLog.go('q1', 'tell'); }
  @IsTest static void deliverQueueUserNone() { LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('q1', 'user,tell'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverQueueUserStart() { Test.startTest(); LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('q1', 'user,tell'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); }
  @IsTest static void deliverQueueUserLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.owner = UserInfo.getUserId(); LjeLog.plan('q1', 'user,tell'); LjeLog.go('e1', 'go q1'); Test.getEventBus().deliver(); }
  @IsTest static void runAsStopQ1Stop() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('q1', 'user,tell'); } Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void runAsStopS1Stop() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('s1', 'user,tell'); } Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void runAsStopF1Stop() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('f1', 'user,tell'); } Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void runAsStopB1Stop() { Test.startTest(); User u = LjeUser.make(); LjeLog.owner = u.Id; System.runAs(u) { LjeLog.go('b1', 'user,tell'); } Test.stopTest(); LjeLog.phase = 'end'; }
}
