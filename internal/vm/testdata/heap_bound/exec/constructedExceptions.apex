List<Exception> kept = new List<Exception>();
for (Integer i = 0; i < 150; i++) {
    kept.add(new HeapBuiltException(i));
    kept.add(new HeapErrException(HeapHolder.big(i)));
}
