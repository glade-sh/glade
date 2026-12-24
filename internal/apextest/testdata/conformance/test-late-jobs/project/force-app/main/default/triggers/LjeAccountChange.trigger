trigger LjeAccountChange on AccountChangeEvent (after insert) {
  LjeLog.act('x1');
}
