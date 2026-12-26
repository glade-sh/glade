@IsTest private class FjbOpQueueFinTest {
  @IsTest static void save() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,save,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void saveLate() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,save,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void edit() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,edit,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void drop() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,drop,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void trig() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,trig,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void some() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,some,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void point() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,point,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void mail() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,mail,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void tried() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,tried,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void many() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,save,edit,drop,trig,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void later() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,later,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void laterDeliver() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,later,raise'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void now() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,now,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nowDeliver() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,now,raise'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void goQ() { FjbLog.begin(); FjbLog.plan('x1', 'note'); FjbLog.plan('q5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'fin x1,go q5,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goQLate() { FjbLog.begin(); FjbLog.plan('x1', 'note'); FjbLog.plan('q5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'fin x1,go q5,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goF() { FjbLog.begin(); FjbLog.plan('x1', 'note'); FjbLog.plan('f5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'fin x1,go f5,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goFLate() { FjbLog.begin(); FjbLog.plan('x1', 'note'); FjbLog.plan('f5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'fin x1,go f5,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goB() { FjbLog.begin(); FjbLog.plan('x1', 'note'); FjbLog.plan('b5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'fin x1,go b5,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goBLate() { FjbLog.begin(); FjbLog.plan('x1', 'note'); FjbLog.plan('b5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'fin x1,go b5,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void goS() { FjbLog.begin(); FjbLog.plan('x1', 'note'); FjbLog.plan('s5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'fin x1,go s5,raise'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void goSLate() { FjbLog.begin(); FjbLog.plan('x1', 'note'); FjbLog.plan('s5', 'note,save'); Test.startTest(); FjbLog.go('q1', 'fin x1,go s5,raise'); FjbLog.stop(); FjbLog.late(); }
  @IsTest static void before() { FjbLog.begin(); FjbLog.plan('x1', 'note'); FjbLog.go('q1', 'fin x1,save,raise'); Test.startTest(); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void nullref() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,save,null'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void baddml() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,save,baddml'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void badsoql() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,save,badsoql'); FjbLog.stop(); FjbLog.tell(); }
  @IsTest static void fine() { FjbLog.begin(); FjbLog.plan('x1', 'note'); Test.startTest(); FjbLog.go('q1', 'fin x1,save,jobs,read'); FjbLog.stop(); FjbLog.tell(); }
}
