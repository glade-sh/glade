@IsTest private class FjbPairFutureTest {
  @IsTest static void futureFirst() { FjbLog.begin(); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('f1', 'edit,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void futureLast() { FjbLog.begin(); Test.startTest(); FjbLog.go('f1', 'edit,raise'); FjbLog.go('f2', 'save,edit,note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void queueFirst() { FjbLog.begin(); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('q1', 'edit,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void queueLast() { FjbLog.begin(); Test.startTest(); FjbLog.go('q1', 'edit,raise'); FjbLog.go('f2', 'save,edit,note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void queueFinFirst() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('q1', 'fin x1,edit,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void queueFinLast() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,edit,raise'); FjbLog.go('f2', 'save,edit,note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void finalizerFirst() { FjbLog.begin(); FjbLog.plan('x1', 'edit,raise'); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('q1', 'save,fin x1'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void finalizerLast() { FjbLog.begin(); FjbLog.plan('x1', 'edit,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1'); FjbLog.go('f2', 'save,edit,note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void batchStartFirst() { FjbLog.begin(); FjbLog.plan('b1.start', 'edit,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void batchStartLast() { FjbLog.begin(); FjbLog.plan('b1.start', 'edit,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.go('f2', 'save,edit,note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void batchExecuteFirst() { FjbLog.begin(); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('b1', 'edit,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void batchExecuteLast() { FjbLog.begin(); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'edit,raise'); FjbLog.go('f2', 'save,edit,note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void batchFinishFirst() { FjbLog.begin(); FjbLog.plan('b1.finish', 'edit,raise'); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void batchFinishLast() { FjbLog.begin(); FjbLog.plan('b1.finish', 'edit,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.go('f2', 'save,edit,note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void schedFirst() { FjbLog.begin(); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('s1', 'edit,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void schedLast() { FjbLog.begin(); Test.startTest(); FjbLog.go('s1', 'edit,raise'); FjbLog.go('f2', 'save,edit,note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void futureLate() { FjbLog.begin(); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('f1', 'edit,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void queueLate() { FjbLog.begin(); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('q1', 'edit,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void batchExecuteLate() { FjbLog.begin(); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('b1', 'edit,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void schedLate() { FjbLog.begin(); Test.startTest(); FjbLog.go('f2', 'save,edit,note'); FjbLog.go('s1', 'edit,raise'); FjbLog.stop(); FjbLog.late(); }
}
