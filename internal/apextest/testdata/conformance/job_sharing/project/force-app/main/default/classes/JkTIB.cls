@IsTest private inherited sharing class JkTIB {
    @TestSetup static void setup() { JkKit.setup(); }
    @IsTest static void stopxxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBI()); } Test.stopTest(); }
    @IsTest static void inxI() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBI()); Test.stopTest(); } }
    @IsTest static void stopWxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBI()); } JkStopW.go(); }
    @IsTest static void inWI() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBI()); JkStopW.go(); } }
    @IsTest static void stopOxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBI()); } JkStopO.go(); }
    @IsTest static void inOI() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBI()); JkStopO.go(); } }
    @IsTest static void stopIxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBI()); } JkStopI.go(); }
    @IsTest static void inII() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBI()); JkStopI.go(); } }
    @IsTest static void stopNxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBI()); } JkStopN.go(); }
    @IsTest static void inNI() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBI()); JkStopN.go(); } }
    @IsTest static void latexI() { User u = JkKit.u(); System.runAs(u) { Database.executeBatch(new JkBI()); } }
    @IsTest static void lateWI() { User u = JkKit.u(); System.runAs(u) { JkSubW.go('BI'); } }
    @IsTest static void lateOI() { User u = JkKit.u(); System.runAs(u) { JkSubO.go('BI'); } }
    @IsTest static void chainWI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParW('BI')); } Test.stopTest(); }
    @IsTest static void chainOI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParO('BI')); } Test.stopTest(); }
    @IsTest static void chainII() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParI('BI')); } Test.stopTest(); }
    @IsTest static void chainNI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParN('BI')); } Test.stopTest(); }
    @IsTest static void stopxxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBN()); } Test.stopTest(); }
    @IsTest static void inxN() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBN()); Test.stopTest(); } }
    @IsTest static void stopWxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBN()); } JkStopW.go(); }
    @IsTest static void inWN() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBN()); JkStopW.go(); } }
    @IsTest static void stopOxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBN()); } JkStopO.go(); }
    @IsTest static void inON() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBN()); JkStopO.go(); } }
    @IsTest static void stopIxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBN()); } JkStopI.go(); }
    @IsTest static void inIN() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBN()); JkStopI.go(); } }
    @IsTest static void stopNxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { Database.executeBatch(new JkBN()); } JkStopN.go(); }
    @IsTest static void inNN() { User u = JkKit.u(); System.runAs(u) { Test.startTest(); Database.executeBatch(new JkBN()); JkStopN.go(); } }
    @IsTest static void latexN() { User u = JkKit.u(); System.runAs(u) { Database.executeBatch(new JkBN()); } }
    @IsTest static void lateWN() { User u = JkKit.u(); System.runAs(u) { JkSubW.go('BN'); } }
    @IsTest static void lateON() { User u = JkKit.u(); System.runAs(u) { JkSubO.go('BN'); } }
    @IsTest static void chainWN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParW('BN')); } Test.stopTest(); }
    @IsTest static void chainON() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParO('BN')); } Test.stopTest(); }
    @IsTest static void chainIN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParI('BN')); } Test.stopTest(); }
    @IsTest static void chainNN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParN('BN')); } Test.stopTest(); }
}
