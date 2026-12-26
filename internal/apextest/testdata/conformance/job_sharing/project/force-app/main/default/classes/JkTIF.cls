@IsTest private inherited sharing class JkTIF {
    @TestSetup static void setup() { JkKit.setup(); }
    @IsTest static void stopxxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFI.go(); } Test.stopTest(); }
    @IsTest static void stopWxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFI.go(); } JkStopW.go(); }
    @IsTest static void stopOxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFI.go(); } JkStopO.go(); }
    @IsTest static void stopIxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFI.go(); } JkStopI.go(); }
    @IsTest static void stopNxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFI.go(); } JkStopN.go(); }
    @IsTest static void latexI() { User u = JkKit.u(); System.runAs(u) { JkFI.go(); } }
    @IsTest static void lateWI() { User u = JkKit.u(); System.runAs(u) { JkSubW.go('FI'); } }
    @IsTest static void lateOI() { User u = JkKit.u(); System.runAs(u) { JkSubO.go('FI'); } }
    @IsTest static void chainlateWI() { User u = JkKit.u(); System.runAs(u) { System.enqueueJob(new JkParW('FI')); } }
    @IsTest static void chainlateOI() { User u = JkKit.u(); System.runAs(u) { System.enqueueJob(new JkParO('FI')); } }
    @IsTest static void chainlateII() { User u = JkKit.u(); System.runAs(u) { System.enqueueJob(new JkParI('FI')); } }
    @IsTest static void chainlateNI() { User u = JkKit.u(); System.runAs(u) { System.enqueueJob(new JkParN('FI')); } }
    @IsTest static void stopxxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFN.go(); } Test.stopTest(); }
    @IsTest static void stopWxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFN.go(); } JkStopW.go(); }
    @IsTest static void stopOxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFN.go(); } JkStopO.go(); }
    @IsTest static void stopIxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFN.go(); } JkStopI.go(); }
    @IsTest static void stopNxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { JkFN.go(); } JkStopN.go(); }
    @IsTest static void latexN() { User u = JkKit.u(); System.runAs(u) { JkFN.go(); } }
    @IsTest static void lateWN() { User u = JkKit.u(); System.runAs(u) { JkSubW.go('FN'); } }
    @IsTest static void lateON() { User u = JkKit.u(); System.runAs(u) { JkSubO.go('FN'); } }
    @IsTest static void chainlateWN() { User u = JkKit.u(); System.runAs(u) { System.enqueueJob(new JkParW('FN')); } }
    @IsTest static void chainlateON() { User u = JkKit.u(); System.runAs(u) { System.enqueueJob(new JkParO('FN')); } }
    @IsTest static void chainlateIN() { User u = JkKit.u(); System.runAs(u) { System.enqueueJob(new JkParI('FN')); } }
    @IsTest static void chainlateNN() { User u = JkKit.u(); System.runAs(u) { System.enqueueJob(new JkParN('FN')); } }
}
