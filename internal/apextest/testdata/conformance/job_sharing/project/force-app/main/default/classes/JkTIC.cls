@IsTest private inherited sharing class JkTIC {
    @TestSetup static void setup() { JkKit.setup(); }
    @IsTest static void stopxxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCI()); } Test.stopTest(); }
    @IsTest static void stopWxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCI()); } JkStopW.go(); }
    @IsTest static void stopOxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCI()); } JkStopO.go(); }
    @IsTest static void stopIxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCI()); } JkStopI.go(); }
    @IsTest static void stopNxI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCI()); } JkStopN.go(); }
    @IsTest static void latexI() { User u = JkKit.u(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCI()); } }
    @IsTest static void lateWI() { User u = JkKit.u(); System.runAs(u) { JkSubW.go('CI'); } }
    @IsTest static void lateOI() { User u = JkKit.u(); System.runAs(u) { JkSubO.go('CI'); } }
    @IsTest static void chainWI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParW('CI')); } Test.stopTest(); }
    @IsTest static void chainOI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParO('CI')); } Test.stopTest(); }
    @IsTest static void chainII() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParI('CI')); } Test.stopTest(); }
    @IsTest static void chainNI() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParN('CI')); } Test.stopTest(); }
    @IsTest static void stopxxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCN()); } Test.stopTest(); }
    @IsTest static void stopWxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCN()); } JkStopW.go(); }
    @IsTest static void stopOxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCN()); } JkStopO.go(); }
    @IsTest static void stopIxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCN()); } JkStopI.go(); }
    @IsTest static void stopNxN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCN()); } JkStopN.go(); }
    @IsTest static void latexN() { User u = JkKit.u(); System.runAs(u) { System.schedule('js' + Crypto.getRandomLong(), '0 0 0 1 1 ? 2050', new JkCN()); } }
    @IsTest static void lateWN() { User u = JkKit.u(); System.runAs(u) { JkSubW.go('CN'); } }
    @IsTest static void lateON() { User u = JkKit.u(); System.runAs(u) { JkSubO.go('CN'); } }
    @IsTest static void chainWN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParW('CN')); } Test.stopTest(); }
    @IsTest static void chainON() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParO('CN')); } Test.stopTest(); }
    @IsTest static void chainIN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParI('CN')); } Test.stopTest(); }
    @IsTest static void chainNN() { User u = JkKit.u(); Test.startTest(); System.runAs(u) { System.enqueueJob(new JkParN('CN')); } Test.stopTest(); }
}
