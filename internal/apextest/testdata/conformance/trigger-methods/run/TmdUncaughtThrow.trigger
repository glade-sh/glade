trigger TmdUncaughtThrow on Account (before insert) {
  if (Trigger.new[0].Name != 'uncaughtThrow') return;
  
  void fail(String m) {
    throw new TmdUse.OopsException(m);
  }
  fail('custom');
}
