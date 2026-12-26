@IsTest private class JsTQI {
    @TestSetup static void setup() { JsKit.setup(); }
    @IsTest static void readIn() { User u = JsKit.u(); System.runAs(u) { Test.startTest(); JsSub.go('QI', 'read'); Test.stopTest(); } }
    @IsTest static void readStop() { User u = JsKit.u(); Test.startTest(); System.runAs(u) { JsSub.go('QI', 'read'); } Test.stopTest(); }
    @IsTest static void readLate() { User u = JsKit.u(); System.runAs(u) { JsSub.go('QI', 'read'); } }
    @IsTest static void readAfter() { User u = JsKit.u(); Test.startTest(); Test.stopTest(); System.runAs(u) { JsSub.go('QI', 'read'); } }
    @IsTest static void readChain() { User u = JsKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JsChain('QI', 'read')); } Test.stopTest(); }
    @IsTest static void dmlIn() { User u = JsKit.u(); System.runAs(u) { Test.startTest(); JsSub.go('QI', 'dml'); Test.stopTest(); } }
    @IsTest static void dmlStop() { User u = JsKit.u(); Test.startTest(); System.runAs(u) { JsSub.go('QI', 'dml'); } Test.stopTest(); }
    @IsTest static void dmlLate() { User u = JsKit.u(); System.runAs(u) { JsSub.go('QI', 'dml'); } }
}
