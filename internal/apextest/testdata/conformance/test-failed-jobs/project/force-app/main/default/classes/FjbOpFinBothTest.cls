@IsTest private class FjbOpFinBothTest {
  @IsTest static void save() { FjbLog.begin(); FjbLog.plan('x1', 'save,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void saveLate() { FjbLog.begin(); FjbLog.plan('x1', 'save,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void edit() { FjbLog.begin(); FjbLog.plan('x1', 'edit,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void drop() { FjbLog.begin(); FjbLog.plan('x1', 'drop,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void trig() { FjbLog.begin(); FjbLog.plan('x1', 'trig,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void some() { FjbLog.begin(); FjbLog.plan('x1', 'some,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void point() { FjbLog.begin(); FjbLog.plan('x1', 'point,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void mail() { FjbLog.begin(); FjbLog.plan('x1', 'mail,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void tried() { FjbLog.begin(); FjbLog.plan('x1', 'tried,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void many() { FjbLog.begin(); FjbLog.plan('x1', 'save,edit,drop,trig,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void later() { FjbLog.begin(); FjbLog.plan('x1', 'later,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void laterDeliver() { FjbLog.begin(); FjbLog.plan('x1', 'later,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void now() { FjbLog.begin(); FjbLog.plan('x1', 'now,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nowDeliver() { FjbLog.begin(); FjbLog.plan('x1', 'now,raise'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void goQ() { FjbLog.begin(); FjbLog.plan('x1', 'go q5,raise'); FjbLog.plan('q5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goQLate() { FjbLog.begin(); FjbLog.plan('x1', 'go q5,raise'); FjbLog.plan('q5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goF() { FjbLog.begin(); FjbLog.plan('x1', 'go f5,raise'); FjbLog.plan('f5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goFLate() { FjbLog.begin(); FjbLog.plan('x1', 'go f5,raise'); FjbLog.plan('f5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goB() { FjbLog.begin(); FjbLog.plan('x1', 'go b5,raise'); FjbLog.plan('b5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goBLate() { FjbLog.begin(); FjbLog.plan('x1', 'go b5,raise'); FjbLog.plan('b5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goS() { FjbLog.begin(); FjbLog.plan('x1', 'go s5,raise'); FjbLog.plan('s5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goSLate() { FjbLog.begin(); FjbLog.plan('x1', 'go s5,raise'); FjbLog.plan('s5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void before() { FjbLog.begin(); FjbLog.plan('x1', 'save,raise'); FjbLog.go('q1', 'save,fin x1,raise'); Test.startTest(); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nullref() { FjbLog.begin(); FjbLog.plan('x1', 'save,null'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void baddml() { FjbLog.begin(); FjbLog.plan('x1', 'save,baddml'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void badsoql() { FjbLog.begin(); FjbLog.plan('x1', 'save,badsoql'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void fine() { FjbLog.begin(); FjbLog.plan('x1', 'save,jobs,read'); Test.startTest(); FjbLog.go('q1', 'save,fin x1,raise'); FjbLog.stop(); FjbLog.tell(); }
}
