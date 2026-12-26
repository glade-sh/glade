@IsTest private class FjbEventTest {
  @IsTest static void laterBefore() { FjbLog.begin(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); Test.startTest(); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void laterInside() { FjbLog.begin(); Test.startTest(); FjbLog.plan('p2', 'later'); FjbLog.act('p2'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void laterBoth() { FjbLog.begin(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); Test.startTest(); FjbLog.plan('p2', 'later'); FjbLog.act('p2'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void laterBeforeJob() { FjbLog.begin(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); Test.startTest(); FjbLog.go('q1', 'note'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void laterBeforeFail() { FjbLog.begin(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); Test.startTest(); FjbLog.go('q1', 'raise'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void laterBeforeFailDeliver() { FjbLog.begin(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); Test.startTest(); FjbLog.go('q1', 'raise'); FjbLog.stopOnly(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void laterBeforeEarlyJob() { FjbLog.begin(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); FjbLog.go('q1', 'note'); Test.startTest(); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void laterDeliverInside() { FjbLog.begin(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); Test.startTest(); FjbLog.deliver(); FjbLog.seen.add('then'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void laterAfter() { FjbLog.begin(); Test.startTest(); FjbLog.stopOnly(); FjbLog.plan('p2', 'later'); FjbLog.act('p2'); FjbLog.tell(); }
  @IsTest static void laterLost() { FjbLog.begin(); Savepoint p = Database.setSavepoint(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); Database.rollback(p); Test.startTest(); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void laterLostInside() { FjbLog.begin(); Test.startTest(); Savepoint p = Database.setSavepoint(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); Database.rollback(p); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void nowBefore() { FjbLog.begin(); FjbLog.plan('p1', 'now'); FjbLog.act('p1'); Test.startTest(); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void nowInside() { FjbLog.begin(); Test.startTest(); FjbLog.plan('p2', 'now'); FjbLog.act('p2'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void nowBoth() { FjbLog.begin(); FjbLog.plan('p1', 'now'); FjbLog.act('p1'); Test.startTest(); FjbLog.plan('p2', 'now'); FjbLog.act('p2'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void nowBeforeJob() { FjbLog.begin(); FjbLog.plan('p1', 'now'); FjbLog.act('p1'); Test.startTest(); FjbLog.go('q1', 'note'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void nowBeforeFail() { FjbLog.begin(); FjbLog.plan('p1', 'now'); FjbLog.act('p1'); Test.startTest(); FjbLog.go('q1', 'raise'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void nowBeforeFailDeliver() { FjbLog.begin(); FjbLog.plan('p1', 'now'); FjbLog.act('p1'); Test.startTest(); FjbLog.go('q1', 'raise'); FjbLog.stopOnly(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void nowBeforeEarlyJob() { FjbLog.begin(); FjbLog.plan('p1', 'now'); FjbLog.act('p1'); FjbLog.go('q1', 'note'); Test.startTest(); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void nowDeliverInside() { FjbLog.begin(); FjbLog.plan('p1', 'now'); FjbLog.act('p1'); Test.startTest(); FjbLog.deliver(); FjbLog.seen.add('then'); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void nowAfter() { FjbLog.begin(); Test.startTest(); FjbLog.stopOnly(); FjbLog.plan('p2', 'now'); FjbLog.act('p2'); FjbLog.tell(); }
  @IsTest static void nowLost() { FjbLog.begin(); Savepoint p = Database.setSavepoint(); FjbLog.plan('p1', 'now'); FjbLog.act('p1'); Database.rollback(p); Test.startTest(); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void nowLostInside() { FjbLog.begin(); Test.startTest(); Savepoint p = Database.setSavepoint(); FjbLog.plan('p1', 'now'); FjbLog.act('p1'); Database.rollback(p); FjbLog.stopOnly(); FjbLog.tell(); }
  @IsTest static void mixed() { FjbLog.begin(); FjbLog.plan('p1', 'later'); FjbLog.act('p1'); Test.startTest(); FjbLog.plan('p2', 'now'); FjbLog.act('p2'); FjbLog.stopOnly(); FjbLog.tell(); }
}
