@IsTest private class JsTXI {
    @TestSetup static void setup() { JsKit.setup(); }
    @IsTest static void readSync() { User u = JsKit.u(); String r = ''; System.runAs(u) { r = JsQI.probe('read'); } throw new JsKit.JsException('JSROWS' + r); }
    @IsTest static void dmlSync() { User u = JsKit.u(); String r = ''; System.runAs(u) { r = JsQI.probe('dml'); } throw new JsKit.JsException('JSROWS' + r); }
    @IsTest static void readOut() { User u = JsKit.u(); JsSub.go('QI', 'read'); }
    @IsTest static void dmlOut() { User u = JsKit.u(); JsSub.go('QI', 'dml'); }
}
