trigger LjeBatchFault on BatchApexErrorEvent (after insert) {
  LjeLog.act('y1');
}
