@IsTest private class LjeEventTest {
  @IsTest static void eventRaiseNone() { LjeLog.go('e1', 'raise'); }
  @IsTest static void eventRaiseStart() { Test.startTest(); LjeLog.go('e1', 'raise'); }
  @IsTest static void eventRaiseLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('e1', 'raise'); }
  @IsTest static void eventRaiseStop() { Test.startTest(); LjeLog.go('e1', 'raise'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void eventQueueNone() { LjeLog.plan('q1', 'raise'); LjeLog.go('e1', 'go q1'); }
  @IsTest static void eventQueueStart() { Test.startTest(); LjeLog.plan('q1', 'raise'); LjeLog.go('e1', 'go q1'); }
  @IsTest static void eventQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q1', 'raise'); LjeLog.go('e1', 'go q1'); }
  @IsTest static void eventQueueStop() { Test.startTest(); LjeLog.plan('q1', 'raise'); LjeLog.go('e1', 'go q1'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void eventFutureNone() { LjeLog.plan('f1', 'raise'); LjeLog.go('e1', 'go f1'); }
  @IsTest static void eventFutureStart() { Test.startTest(); LjeLog.plan('f1', 'raise'); LjeLog.go('e1', 'go f1'); }
  @IsTest static void eventFutureLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('f1', 'raise'); LjeLog.go('e1', 'go f1'); }
  @IsTest static void eventFutureStop() { Test.startTest(); LjeLog.plan('f1', 'raise'); LjeLog.go('e1', 'go f1'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void eventBatchNone() { LjeLog.plan('b1', 'raise'); LjeLog.go('e1', 'go b1'); }
  @IsTest static void eventBatchStart() { Test.startTest(); LjeLog.plan('b1', 'raise'); LjeLog.go('e1', 'go b1'); }
  @IsTest static void eventBatchLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('b1', 'raise'); LjeLog.go('e1', 'go b1'); }
  @IsTest static void eventBatchStop() { Test.startTest(); LjeLog.plan('b1', 'raise'); LjeLog.go('e1', 'go b1'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void eventThenQueueNone() { LjeLog.go('e1', 'note'); LjeLog.go('q1', 'tell'); }
  @IsTest static void eventThenQueueStart() { Test.startTest(); LjeLog.go('e1', 'note'); LjeLog.go('q1', 'tell'); }
  @IsTest static void eventThenQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.go('e1', 'note'); LjeLog.go('q1', 'tell'); }
  @IsTest static void eventThenQueueStop() { Test.startTest(); LjeLog.go('e1', 'note'); LjeLog.go('q1', 'tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queueThenEventNone() { LjeLog.plan('q2', 'tell'); LjeLog.go('q1', 'note'); LjeLog.go('e1', 'note,go q2'); }
  @IsTest static void queueThenEventStart() { Test.startTest(); LjeLog.plan('q2', 'tell'); LjeLog.go('q1', 'note'); LjeLog.go('e1', 'note,go q2'); }
  @IsTest static void queueThenEventLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'tell'); LjeLog.go('q1', 'note'); LjeLog.go('e1', 'note,go q2'); }
  @IsTest static void queueThenEventStop() { Test.startTest(); LjeLog.plan('q2', 'tell'); LjeLog.go('q1', 'note'); LjeLog.go('e1', 'note,go q2'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void queuePublishesNone() { LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('q1', 'go e1'); }
  @IsTest static void queuePublishesStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('q1', 'go e1'); }
  @IsTest static void queuePublishesLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('q1', 'go e1'); }
  @IsTest static void queuePublishesStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('q1', 'go e1'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void futurePublishesNone() { LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('f1', 'go e1'); }
  @IsTest static void futurePublishesStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('f1', 'go e1'); }
  @IsTest static void futurePublishesLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('f1', 'go e1'); }
  @IsTest static void futurePublishesStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('f1', 'go e1'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void batchPublishesNone() { LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('b1', 'go e1'); }
  @IsTest static void batchPublishesStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('b1', 'go e1'); }
  @IsTest static void batchPublishesLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('b1', 'go e1'); }
  @IsTest static void batchPublishesStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('b1', 'go e1'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void schedPublishesNone() { LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('s1', 'go e1'); }
  @IsTest static void schedPublishesStart() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('s1', 'go e1'); }
  @IsTest static void schedPublishesLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('s1', 'go e1'); }
  @IsTest static void schedPublishesStop() { Test.startTest(); LjeLog.plan('q2', 'raise'); LjeLog.plan('e1', 'go q2'); LjeLog.go('s1', 'go e1'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void publishThenReadNone() { LjeLog.plan('e1', 'note'); LjeLog.go('q1', 'go e1'); LjeLog.go('q2', 'tell'); }
  @IsTest static void publishThenReadStart() { Test.startTest(); LjeLog.plan('e1', 'note'); LjeLog.go('q1', 'go e1'); LjeLog.go('q2', 'tell'); }
  @IsTest static void publishThenReadLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; LjeLog.plan('e1', 'note'); LjeLog.go('q1', 'go e1'); LjeLog.go('q2', 'tell'); }
  @IsTest static void publishThenReadStop() { Test.startTest(); LjeLog.plan('e1', 'note'); LjeLog.go('q1', 'go e1'); LjeLog.go('q2', 'tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void changeQueueNone() { Test.enableChangeDataCapture(); LjeLog.plan('q1', 'raise'); LjeLog.plan('x1', 'go q1');  insert new Account(Name = 'body'); }
  @IsTest static void changeQueueStart() { Test.startTest(); Test.enableChangeDataCapture(); LjeLog.plan('q1', 'raise'); LjeLog.plan('x1', 'go q1');  insert new Account(Name = 'body'); }
  @IsTest static void changeQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.enableChangeDataCapture(); LjeLog.plan('q1', 'raise'); LjeLog.plan('x1', 'go q1');  insert new Account(Name = 'body'); }
  @IsTest static void changeQueueStop() { Test.startTest(); Test.enableChangeDataCapture(); LjeLog.plan('q1', 'raise'); LjeLog.plan('x1', 'go q1');  insert new Account(Name = 'body'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void changeThenQueueNone() { Test.enableChangeDataCapture(); LjeLog.plan('x1', 'note');  insert new Account(Name = 'body'); LjeLog.go('q1', 'tell'); }
  @IsTest static void changeThenQueueStart() { Test.startTest(); Test.enableChangeDataCapture(); LjeLog.plan('x1', 'note');  insert new Account(Name = 'body'); LjeLog.go('q1', 'tell'); }
  @IsTest static void changeThenQueueLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.enableChangeDataCapture(); LjeLog.plan('x1', 'note');  insert new Account(Name = 'body'); LjeLog.go('q1', 'tell'); }
  @IsTest static void changeThenQueueStop() { Test.startTest(); Test.enableChangeDataCapture(); LjeLog.plan('x1', 'note');  insert new Account(Name = 'body'); LjeLog.go('q1', 'tell'); Test.stopTest(); LjeLog.phase = 'end'; }
  @IsTest static void jobChangeNone() { Test.enableChangeDataCapture(); LjeLog.plan('q2', 'raise'); LjeLog.plan('x1', 'go q2'); LjeLog.go('q1', 'save'); }
  @IsTest static void jobChangeStart() { Test.startTest(); Test.enableChangeDataCapture(); LjeLog.plan('q2', 'raise'); LjeLog.plan('x1', 'go q2'); LjeLog.go('q1', 'save'); }
  @IsTest static void jobChangeLeft() { Test.startTest(); Test.stopTest(); LjeLog.phase = 'left'; Test.enableChangeDataCapture(); LjeLog.plan('q2', 'raise'); LjeLog.plan('x1', 'go q2'); LjeLog.go('q1', 'save'); }
  @IsTest static void jobChangeStop() { Test.startTest(); Test.enableChangeDataCapture(); LjeLog.plan('q2', 'raise'); LjeLog.plan('x1', 'go q2'); LjeLog.go('q1', 'save'); Test.stopTest(); LjeLog.phase = 'end'; }
}
