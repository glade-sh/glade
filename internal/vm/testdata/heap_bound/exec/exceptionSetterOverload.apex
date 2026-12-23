List<HeapCodedException> kept = new List<HeapCodedException>();
for (Integer i = 0; i < 90; i++) {
    HeapCodedException raised = new HeapCodedException();
    kept.add(raised);
    raised.setMessage(i);
    raised.setMessage(HeapHolder.big(i));
}
