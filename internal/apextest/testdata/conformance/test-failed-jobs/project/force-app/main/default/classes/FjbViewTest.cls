@IsTest private class FjbViewTest {
  @IsTest static void futureNone() { FjbLog.begin(); FjbLog.go('f1', 'note'); FjbLog.tell(); }
  @IsTest static void futureStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('f1', 'note'); FjbLog.tell(); }
  @IsTest static void futureLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('f1', 'note'); FjbLog.tell(); }
  @IsTest static void futureStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('f1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void futureLate() { FjbLog.begin(); FjbLog.go('f1', 'note'); FjbLog.late(); }
  @IsTest static void queueNone() { FjbLog.begin(); FjbLog.go('q1', 'note'); FjbLog.tell(); }
  @IsTest static void queueStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('q1', 'note'); FjbLog.tell(); }
  @IsTest static void queueLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('q1', 'note'); FjbLog.tell(); }
  @IsTest static void queueStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('q1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void queueLate() { FjbLog.begin(); FjbLog.go('q1', 'note'); FjbLog.late(); }
  @IsTest static void queueFinNone() { FjbLog.begin(); FjbLog.go('q1', 'fin x1'); FjbLog.tell(); }
  @IsTest static void queueFinStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('q1', 'fin x1'); FjbLog.tell(); }
  @IsTest static void queueFinLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('q1', 'fin x1'); FjbLog.tell(); }
  @IsTest static void queueFinStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('q1', 'fin x1'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void queueFinLate() { FjbLog.begin(); FjbLog.go('q1', 'fin x1'); FjbLog.late(); }
  @IsTest static void delayNone() { FjbLog.begin(); FjbLog.go('d1', 'note'); FjbLog.tell(); }
  @IsTest static void delayStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('d1', 'note'); FjbLog.tell(); }
  @IsTest static void delayLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('d1', 'note'); FjbLog.tell(); }
  @IsTest static void delayStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('d1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void delayLate() { FjbLog.begin(); FjbLog.go('d1', 'note'); FjbLog.late(); }
  @IsTest static void batchNone() { FjbLog.begin(); FjbLog.go('b1', 'note'); FjbLog.tell(); }
  @IsTest static void batchStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.tell(); }
  @IsTest static void batchLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('b1', 'note'); FjbLog.tell(); }
  @IsTest static void batchStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void batchLate() { FjbLog.begin(); FjbLog.go('b1', 'note'); FjbLog.late(); }
  @IsTest static void batchOneNone() { FjbLog.begin(); FjbLog.go('o1', 'note'); FjbLog.tell(); }
  @IsTest static void batchOneStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('o1', 'note'); FjbLog.tell(); }
  @IsTest static void batchOneLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('o1', 'note'); FjbLog.tell(); }
  @IsTest static void batchOneStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('o1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void batchOneLate() { FjbLog.begin(); FjbLog.go('o1', 'note'); FjbLog.late(); }
  @IsTest static void locatorNone() { FjbLog.begin(); FjbLog.go('l1', 'note'); FjbLog.tell(); }
  @IsTest static void locatorStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.tell(); }
  @IsTest static void locatorLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('l1', 'note'); FjbLog.tell(); }
  @IsTest static void locatorStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void locatorLate() { FjbLog.begin(); FjbLog.go('l1', 'note'); FjbLog.late(); }
  @IsTest static void wideNone() { FjbLog.begin(); FjbLog.go('w1', 'note'); FjbLog.tell(); }
  @IsTest static void wideStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('w1', 'note'); FjbLog.tell(); }
  @IsTest static void wideLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('w1', 'note'); FjbLog.tell(); }
  @IsTest static void wideStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('w1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void wideLate() { FjbLog.begin(); FjbLog.go('w1', 'note'); FjbLog.late(); }
  @IsTest static void nobodyNone() { FjbLog.begin(); FjbLog.go('y1', 'note'); FjbLog.tell(); }
  @IsTest static void nobodyStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('y1', 'note'); FjbLog.tell(); }
  @IsTest static void nobodyLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('y1', 'note'); FjbLog.tell(); }
  @IsTest static void nobodyStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('y1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void nobodyLate() { FjbLog.begin(); FjbLog.go('y1', 'note'); FjbLog.late(); }
  @IsTest static void schedNone() { FjbLog.begin(); FjbLog.go('s1', 'note'); FjbLog.tell(); }
  @IsTest static void schedStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('s1', 'note'); FjbLog.tell(); }
  @IsTest static void schedLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('s1', 'note'); FjbLog.tell(); }
  @IsTest static void schedStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('s1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void schedLate() { FjbLog.begin(); FjbLog.go('s1', 'note'); FjbLog.late(); }
  @IsTest static void laterNone() { FjbLog.begin(); FjbLog.go('t1', 'note'); FjbLog.tell(); }
  @IsTest static void laterStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('t1', 'note'); FjbLog.tell(); }
  @IsTest static void laterLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('t1', 'note'); FjbLog.tell(); }
  @IsTest static void laterStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('t1', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void laterLate() { FjbLog.begin(); FjbLog.go('t1', 'note'); FjbLog.late(); }
  @IsTest static void allNone() { FjbLog.begin(); FjbLog.go('f1', 'note'); FjbLog.go('s2', 'note'); FjbLog.go('q3', 'note'); FjbLog.go('l4', 'note'); FjbLog.go('b5', 'note'); FjbLog.go('q6', 'note'); FjbLog.tell(); }
  @IsTest static void allStart() { FjbLog.begin(); Test.startTest(); FjbLog.go('f1', 'note'); FjbLog.go('s2', 'note'); FjbLog.go('q3', 'note'); FjbLog.go('l4', 'note'); FjbLog.go('b5', 'note'); FjbLog.go('q6', 'note'); FjbLog.tell(); }
  @IsTest static void allLeft() { FjbLog.begin(); Test.startTest(); Test.stopTest(); FjbLog.go('f1', 'note'); FjbLog.go('s2', 'note'); FjbLog.go('q3', 'note'); FjbLog.go('l4', 'note'); FjbLog.go('b5', 'note'); FjbLog.go('q6', 'note'); FjbLog.tell(); }
  @IsTest static void allStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('f1', 'note'); FjbLog.go('s2', 'note'); FjbLog.go('q3', 'note'); FjbLog.go('l4', 'note'); FjbLog.go('b5', 'note'); FjbLog.go('q6', 'note'); FjbLog.stop(); FjbLog.seen.add(FjbLog.workers()); FjbLog.tell(); }
  @IsTest static void allLate() { FjbLog.begin(); FjbLog.go('f1', 'note'); FjbLog.go('s2', 'note'); FjbLog.go('q3', 'note'); FjbLog.go('l4', 'note'); FjbLog.go('b5', 'note'); FjbLog.go('q6', 'note'); FjbLog.late(); }
  @IsTest static void abortQBefore() { FjbLog.begin(); Test.startTest(); FjbLog.go('q1', 'note'); FjbLog.abort('Queueable'); FjbLog.tell(); }
  @IsTest static void abortQStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('q1', 'note'); FjbLog.abort('Queueable'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void abortBBefore() { FjbLog.begin(); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.abort('BatchApex'); FjbLog.tell(); }
  @IsTest static void abortBStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.abort('BatchApex'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void abortLBefore() { FjbLog.begin(); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.abort('BatchApex'); FjbLog.tell(); }
  @IsTest static void abortLStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.abort('BatchApex'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void abortSBefore() { FjbLog.begin(); Test.startTest(); FjbLog.go('s1', 'note'); FjbLog.abort('ScheduledApex'); FjbLog.tell(); }
  @IsTest static void abortSStop() { FjbLog.begin(); Test.startTest(); FjbLog.go('s1', 'note'); FjbLog.abort('ScheduledApex'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void wideWorkersStart() { FjbLog.begin(); FjbLog.plan('w1.start', 'jobs,workers'); Test.startTest(); FjbLog.go('w1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void wideWorkersExecute() { FjbLog.begin(); Test.startTest(); FjbLog.go('w1', 'jobs,workers'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void wideWorkersFinish() { FjbLog.begin(); FjbLog.plan('w1.finish', 'jobs,workers'); Test.startTest(); FjbLog.go('w1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nobodyWorkersStart() { FjbLog.begin(); FjbLog.plan('y1.start', 'jobs,workers'); Test.startTest(); FjbLog.go('y1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nobodyWorkersExecute() { FjbLog.begin(); Test.startTest(); FjbLog.go('y1', 'jobs,workers'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nobodyWorkersFinish() { FjbLog.begin(); FjbLog.plan('y1.finish', 'jobs,workers'); Test.startTest(); FjbLog.go('y1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorWorkersStart() { FjbLog.begin(); FjbLog.plan('l1.start', 'jobs,workers'); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorWorkersExecute() { FjbLog.begin(); Test.startTest(); FjbLog.go('l1', 'jobs,workers'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void locatorWorkersFinish() { FjbLog.begin(); FjbLog.plan('l1.finish', 'jobs,workers'); Test.startTest(); FjbLog.go('l1', 'note'); FjbLog.stop(); FjbLog.tell(); }
}
