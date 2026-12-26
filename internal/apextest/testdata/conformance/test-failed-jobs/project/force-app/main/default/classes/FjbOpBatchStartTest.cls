@IsTest private class FjbOpBatchStartTest {
  @IsTest static void save() { FjbLog.begin(); FjbLog.plan('b1.start', 'save,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void saveLate() { FjbLog.begin(); FjbLog.plan('b1.start', 'save,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void edit() { FjbLog.begin(); FjbLog.plan('b1.start', 'edit,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void drop() { FjbLog.begin(); FjbLog.plan('b1.start', 'drop,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void trig() { FjbLog.begin(); FjbLog.plan('b1.start', 'trig,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void some() { FjbLog.begin(); FjbLog.plan('b1.start', 'some,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void point() { FjbLog.begin(); FjbLog.plan('b1.start', 'point,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void mail() { FjbLog.begin(); FjbLog.plan('b1.start', 'mail,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void tried() { FjbLog.begin(); FjbLog.plan('b1.start', 'tried,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void many() { FjbLog.begin(); FjbLog.plan('b1.start', 'save,edit,drop,trig,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void later() { FjbLog.begin(); FjbLog.plan('b1.start', 'later,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void laterDeliver() { FjbLog.begin(); FjbLog.plan('b1.start', 'later,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void now() { FjbLog.begin(); FjbLog.plan('b1.start', 'now,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nowDeliver() { FjbLog.begin(); FjbLog.plan('b1.start', 'now,raise'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void goQ() { FjbLog.begin(); FjbLog.plan('b1.start', 'go q5,raise'); FjbLog.plan('b1.finish', 'note'); FjbLog.plan('q5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goQLate() { FjbLog.begin(); FjbLog.plan('b1.start', 'go q5,raise'); FjbLog.plan('b1.finish', 'note'); FjbLog.plan('q5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goF() { FjbLog.begin(); FjbLog.plan('b1.start', 'go f5,raise'); FjbLog.plan('b1.finish', 'note'); FjbLog.plan('f5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goFLate() { FjbLog.begin(); FjbLog.plan('b1.start', 'go f5,raise'); FjbLog.plan('b1.finish', 'note'); FjbLog.plan('f5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goB() { FjbLog.begin(); FjbLog.plan('b1.start', 'go b5,raise'); FjbLog.plan('b1.finish', 'note'); FjbLog.plan('b5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goBLate() { FjbLog.begin(); FjbLog.plan('b1.start', 'go b5,raise'); FjbLog.plan('b1.finish', 'note'); FjbLog.plan('b5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goS() { FjbLog.begin(); FjbLog.plan('b1.start', 'go s5,raise'); FjbLog.plan('b1.finish', 'note'); FjbLog.plan('s5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goSLate() { FjbLog.begin(); FjbLog.plan('b1.start', 'go s5,raise'); FjbLog.plan('b1.finish', 'note'); FjbLog.plan('s5', 'note,save'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void before() { FjbLog.begin(); FjbLog.plan('b1.start', 'save,raise'); FjbLog.plan('b1.finish', 'note'); FjbLog.go('b1', 'note'); Test.startTest(); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nullref() { FjbLog.begin(); FjbLog.plan('b1.start', 'save,null'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void baddml() { FjbLog.begin(); FjbLog.plan('b1.start', 'save,baddml'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void badsoql() { FjbLog.begin(); FjbLog.plan('b1.start', 'save,badsoql'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void fine() { FjbLog.begin(); FjbLog.plan('b1.start', 'save,jobs,read'); FjbLog.plan('b1.finish', 'note'); Test.startTest(); FjbLog.go('b1', 'note'); FjbLog.stop(); FjbLog.tell(); }
}
