@IsTest private class JlTN {
    @TestSetup static void setup() { JlKit.setup(); }
    @IsTest static void stdQSync() { User u = JlKit.u(); String r = ''; System.runAs(u) { r = JlQN.probe('q'); } throw new JlKit.JsException('JSROWS' + r); }
    @IsTest static void stdQIn() { User u = JlKit.u(); System.runAs(u) { Test.startTest(); System.enqueueJob(new JlQN('q')); Test.stopTest(); } }
    @IsTest static void stdQStop() { User u = JlKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JlQN('q')); } Test.stopTest(); }
    @IsTest static void stdQLate() { User u = JlKit.u(); System.runAs(u) { System.enqueueJob(new JlQN('q')); } }
    @IsTest static void stdQFut() { User u = JlKit.u(); Test.startTest(); System.runAs(u) { JlQN.go('q'); } Test.stopTest(); }
    @IsTest static void stdQFutlate() { User u = JlKit.u(); System.runAs(u) { JlQN.go('q'); } }
    @IsTest static void stdMSync() { User u = JlKit.u(); String r = ''; System.runAs(u) { r = JlQN.probe('m'); } throw new JlKit.JsException('JSROWS' + r); }
    @IsTest static void stdMIn() { User u = JlKit.u(); System.runAs(u) { Test.startTest(); System.enqueueJob(new JlQN('m')); Test.stopTest(); } }
    @IsTest static void stdMStop() { User u = JlKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JlQN('m')); } Test.stopTest(); }
    @IsTest static void stdMLate() { User u = JlKit.u(); System.runAs(u) { System.enqueueJob(new JlQN('m')); } }
    @IsTest static void stdMFut() { User u = JlKit.u(); Test.startTest(); System.runAs(u) { JlQN.go('m'); } Test.stopTest(); }
    @IsTest static void stdMFutlate() { User u = JlKit.u(); System.runAs(u) { JlQN.go('m'); } }
    @IsTest static void stdPSync() { User u = JlKit.u(); String r = ''; System.runAs(u) { r = JlQN.probe('p'); } throw new JlKit.JsException('JSROWS' + r); }
    @IsTest static void stdPIn() { User u = JlKit.u(); System.runAs(u) { Test.startTest(); System.enqueueJob(new JlQN('p')); Test.stopTest(); } }
    @IsTest static void stdPStop() { User u = JlKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JlQN('p')); } Test.stopTest(); }
    @IsTest static void stdPLate() { User u = JlKit.u(); System.runAs(u) { System.enqueueJob(new JlQN('p')); } }
    @IsTest static void stdPFut() { User u = JlKit.u(); Test.startTest(); System.runAs(u) { JlQN.go('p'); } Test.stopTest(); }
    @IsTest static void stdPFutlate() { User u = JlKit.u(); System.runAs(u) { JlQN.go('p'); } }
    @IsTest static void admQSync() { User u = JlKit.a(); String r = ''; System.runAs(u) { r = JlQN.probe('q'); } throw new JlKit.JsException('JSROWS' + r); }
    @IsTest static void admQIn() { User u = JlKit.a(); System.runAs(u) { Test.startTest(); System.enqueueJob(new JlQN('q')); Test.stopTest(); } }
    @IsTest static void admQStop() { User u = JlKit.a(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JlQN('q')); } Test.stopTest(); }
    @IsTest static void admQLate() { User u = JlKit.a(); System.runAs(u) { System.enqueueJob(new JlQN('q')); } }
    @IsTest static void admQFut() { User u = JlKit.a(); Test.startTest(); System.runAs(u) { JlQN.go('q'); } Test.stopTest(); }
    @IsTest static void admQFutlate() { User u = JlKit.a(); System.runAs(u) { JlQN.go('q'); } }
    @IsTest static void admMSync() { User u = JlKit.a(); String r = ''; System.runAs(u) { r = JlQN.probe('m'); } throw new JlKit.JsException('JSROWS' + r); }
    @IsTest static void admMIn() { User u = JlKit.a(); System.runAs(u) { Test.startTest(); System.enqueueJob(new JlQN('m')); Test.stopTest(); } }
    @IsTest static void admMStop() { User u = JlKit.a(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JlQN('m')); } Test.stopTest(); }
    @IsTest static void admMLate() { User u = JlKit.a(); System.runAs(u) { System.enqueueJob(new JlQN('m')); } }
    @IsTest static void admMFut() { User u = JlKit.a(); Test.startTest(); System.runAs(u) { JlQN.go('m'); } Test.stopTest(); }
    @IsTest static void admMFutlate() { User u = JlKit.a(); System.runAs(u) { JlQN.go('m'); } }
    @IsTest static void admPSync() { User u = JlKit.a(); String r = ''; System.runAs(u) { r = JlQN.probe('p'); } throw new JlKit.JsException('JSROWS' + r); }
    @IsTest static void admPIn() { User u = JlKit.a(); System.runAs(u) { Test.startTest(); System.enqueueJob(new JlQN('p')); Test.stopTest(); } }
    @IsTest static void admPStop() { User u = JlKit.a(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JlQN('p')); } Test.stopTest(); }
    @IsTest static void admPLate() { User u = JlKit.a(); System.runAs(u) { System.enqueueJob(new JlQN('p')); } }
    @IsTest static void admPFut() { User u = JlKit.a(); Test.startTest(); System.runAs(u) { JlQN.go('p'); } Test.stopTest(); }
    @IsTest static void admPFutlate() { User u = JlKit.a(); System.runAs(u) { JlQN.go('p'); } }
}
