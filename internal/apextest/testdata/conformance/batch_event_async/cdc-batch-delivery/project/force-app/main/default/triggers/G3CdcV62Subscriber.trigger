trigger G3CdcV62Subscriber on G3CdcV62__ChangeEvent (after insert) {
    G3CdcV62Batch.observe('trigger');
    System.enqueueJob(new G3CdcV62Batch.Child());
}
