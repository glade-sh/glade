@IsTest private class FjbTraceTest {
  @IsTest static void startRaise() { FjbLog.begin(); FjbLog.plan('trace', 'x'); FjbLog.plan('r1.start', 'raise'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void startNull() { FjbLog.begin(); FjbLog.plan('trace', 'x'); FjbLog.plan('r1.start', 'null'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void startBaddml() { FjbLog.begin(); FjbLog.plan('trace', 'x'); FjbLog.plan('r1.start', 'baddml'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void startIllegal() { FjbLog.begin(); FjbLog.plan('trace', 'x'); FjbLog.plan('r1.start', 'illegal'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void executeRaise() { FjbLog.begin(); FjbLog.plan('trace', 'x'); Test.startTest(); FjbLog.go('r1', 'raise'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void executeNull() { FjbLog.begin(); FjbLog.plan('trace', 'x'); Test.startTest(); FjbLog.go('r1', 'null'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void executeBaddml() { FjbLog.begin(); FjbLog.plan('trace', 'x'); Test.startTest(); FjbLog.go('r1', 'baddml'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void executeIllegal() { FjbLog.begin(); FjbLog.plan('trace', 'x'); Test.startTest(); FjbLog.go('r1', 'illegal'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void finishRaise() { FjbLog.begin(); FjbLog.plan('trace', 'x'); FjbLog.plan('r1.finish', 'raise'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void finishNull() { FjbLog.begin(); FjbLog.plan('trace', 'x'); FjbLog.plan('r1.finish', 'null'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void finishBaddml() { FjbLog.begin(); FjbLog.plan('trace', 'x'); FjbLog.plan('r1.finish', 'baddml'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
  @IsTest static void finishIllegal() { FjbLog.begin(); FjbLog.plan('trace', 'x'); FjbLog.plan('r1.finish', 'illegal'); Test.startTest(); FjbLog.go('r1', 'note'); FjbLog.stop(); FjbLog.deliver(); FjbLog.tell(); }
}
