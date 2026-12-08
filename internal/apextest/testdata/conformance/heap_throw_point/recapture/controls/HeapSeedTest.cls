@IsTest private class HeapSeedTest {
        @IsTest static void direct() { Integer h = Limits.getHeapSize(); System.assert(false, 'seed='+h); }
        @IsTest static void directAgain() { Integer h = Limits.getHeapSize(); System.assert(false, 'seed='+h); }
        @IsTest static void args() { HeapSeedWorker.sampleArgs('list',60000000); }
        @IsTest static void crossClass() { HeapSeedWorker.sample(); }
        @IsTest static void withFuture() { Test.startTest(); HeapSeedWorker.runFuture(); Test.stopTest(); }
        @IsTest static void withQueueable() { Test.startTest(); System.enqueueJob(new HeapSeedWorker()); Test.stopTest(); }
    }