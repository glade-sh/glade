@IsTest private class ElmImplicitTest {
    @IsTest static void queueable() { System.enqueueJob(new ElmJobs('standalone')); }
    @IsTest static void chain() { System.enqueueJob(new ElmJobs('parent')); }
    @IsTest static void finalizer() { System.enqueueJob(new ElmJobs('attach')); }
    @IsTest static void futureJob() { ElmJobs.futureJob(); }
    @IsTest static void triggeredFuture() { insert new Account(Name='Elm-future-VERSION'); }
    @IsTest static void batchChunks() { Database.executeBatch(new ElmJobs('batch'),1); }
}
