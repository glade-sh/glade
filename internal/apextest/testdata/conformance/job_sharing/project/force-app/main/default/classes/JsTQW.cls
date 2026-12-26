@IsTest private class JsTQW {
    @TestSetup static void setup() { JsKit.setup(); }
    @IsTest static void readIn() { User u = JsKit.u(); System.runAs(u) { Test.startTest(); JsSub.go('QW', 'read'); Test.stopTest(); } }
    @IsTest static void readStop() { User u = JsKit.u(); Test.startTest(); System.runAs(u) { JsSub.go('QW', 'read'); } Test.stopTest(); }
    @IsTest static void readLate() { User u = JsKit.u(); System.runAs(u) { JsSub.go('QW', 'read'); } }
    @IsTest static void readAfter() { User u = JsKit.u(); Test.startTest(); Test.stopTest(); System.runAs(u) { JsSub.go('QW', 'read'); } }
    @IsTest static void readChain() { User u = JsKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JsChain('QW', 'read')); } Test.stopTest(); }
    @IsTest static void dmlIn() { User u = JsKit.u(); System.runAs(u) { Test.startTest(); JsSub.go('QW', 'dml'); Test.stopTest(); } }
    @IsTest static void dmlStop() { User u = JsKit.u(); Test.startTest(); System.runAs(u) { JsSub.go('QW', 'dml'); } Test.stopTest(); }
    @IsTest static void dmlLate() { User u = JsKit.u(); System.runAs(u) { JsSub.go('QW', 'dml'); } }
}
