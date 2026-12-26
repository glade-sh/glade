@IsTest private class FjbOpBatchFinishTest {
  @IsTest static void save() { FjbLog.begin(); FjbLog.plan('b1.finish', 'save,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void saveLate() { FjbLog.begin(); FjbLog.plan('b1.finish', 'save,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void edit() { FjbLog.begin(); FjbLog.plan('b1.finish', 'edit,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void drop() { FjbLog.begin(); FjbLog.plan('b1.finish', 'drop,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void trig() { FjbLog.begin(); FjbLog.plan('b1.finish', 'trig,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void some() { FjbLog.begin(); FjbLog.plan('b1.finish', 'some,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void point() { FjbLog.begin(); FjbLog.plan('b1.finish', 'point,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void mail() { FjbLog.begin(); FjbLog.plan('b1.finish', 'mail,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void tried() { FjbLog.begin(); FjbLog.plan('b1.finish', 'tried,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void many() { FjbLog.begin(); FjbLog.plan('b1.finish', 'save,edit,drop,trig,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void later() { FjbLog.begin(); FjbLog.plan('b1.finish', 'later,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void laterDeliver() { FjbLog.begin(); FjbLog.plan('b1.finish', 'later,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void now() { FjbLog.begin(); FjbLog.plan('b1.finish', 'now,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nowDeliver() { FjbLog.begin(); FjbLog.plan('b1.finish', 'now,raise'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void goQ() { FjbLog.begin(); FjbLog.plan('b1.finish', 'go q5,raise'); FjbLog.plan('q5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goQLate() { FjbLog.begin(); FjbLog.plan('b1.finish', 'go q5,raise'); FjbLog.plan('q5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goF() { FjbLog.begin(); FjbLog.plan('b1.finish', 'go f5,raise'); FjbLog.plan('f5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goFLate() { FjbLog.begin(); FjbLog.plan('b1.finish', 'go f5,raise'); FjbLog.plan('f5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goB() { FjbLog.begin(); FjbLog.plan('b1.finish', 'go b5,raise'); FjbLog.plan('b5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goBLate() { FjbLog.begin(); FjbLog.plan('b1.finish', 'go b5,raise'); FjbLog.plan('b5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goS() { FjbLog.begin(); FjbLog.plan('b1.finish', 'go s5,raise'); FjbLog.plan('s5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goSLate() { FjbLog.begin(); FjbLog.plan('b1.finish', 'go s5,raise'); FjbLog.plan('s5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void before() { FjbLog.begin(); FjbLog.plan('b1.finish', 'save,raise'); FjbLog.go('b1', 'save'); Test.startTest(); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nullref() { FjbLog.begin(); FjbLog.plan('b1.finish', 'save,null'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void baddml() { FjbLog.begin(); FjbLog.plan('b1.finish', 'save,baddml'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void badsoql() { FjbLog.begin(); FjbLog.plan('b1.finish', 'save,badsoql'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void fine() { FjbLog.begin(); FjbLog.plan('b1.finish', 'save,jobs,read'); Test.startTest(); FjbLog.go('b1', 'save'); FjbLog.stop(); FjbLog.tell(); }
}
