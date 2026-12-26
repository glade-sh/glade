@IsTest private class JsTXN {
    @TestSetup static void setup() { JsKit.setup(); }
    @IsTest static void readSync() { User u = JsKit.u(); String r = ''; System.runAs(u) { r = JsQN.probe('read'); } throw new JsKit.JsException('JSROWS' + r); }
    @IsTest static void dmlSync() { User u = JsKit.u(); String r = ''; System.runAs(u) { r = JsQN.probe('dml'); } throw new JsKit.JsException('JSROWS' + r); }
    @IsTest static void readOut() { User u = JsKit.u(); JsSub.go('QN', 'read'); }
    @IsTest static void dmlOut() { User u = JsKit.u(); JsSub.go('QN', 'dml'); }
}
