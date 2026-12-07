@IsTest private class VersionProbe3dee528c78f7 {
    @IsTest static void probe() {
TransactionDml.dataRow('AnonParent');
System.enqueueJob(new TransactionQueue(true,'AnonQueueSetup',false));
System.enqueueJob(new TransactionQueue(false,'AnonQueueData',false));
Database.executeBatch(new TransactionBatch(),1);
System.enqueueJob(new TransactionQueue(true,'AnonFinalizerSetup',true));

    }
}
