Database.executeBatch(new LarchBatchVERSION('Larch-VERSION-direct'), 1);
System.enqueueJob(new LarchQueueVERSION('Larch-VERSION-queue'));
System.scheduleBatch(new LarchBatchVERSION('Larch-VERSION-scheduled'), 'Larch-VERSION-schedule', 0, 1);
System.debug('G6|submitted');
