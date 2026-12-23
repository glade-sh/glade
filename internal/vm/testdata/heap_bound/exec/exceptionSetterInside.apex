List<HeapCodedException> kept = new List<HeapCodedException>();
for (Integer i = 0; i < 40; i++) {
    HeapCodedException raised = new HeapCodedException();
    kept.add(raised);
    raised.tellThroughSuper(HeapHolder.big(i));
    raised = new HeapCodedException();
    kept.add(raised);
    raised.tell(HeapHolder.big(i));
    raised = new HeapCodedException();
    kept.add(raised);
    raised.setMessage(new List<Integer>{ i });
    raised.blame(new HeapErrException(HeapHolder.big(i)));
}
