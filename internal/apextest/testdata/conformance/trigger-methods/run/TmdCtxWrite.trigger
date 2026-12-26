trigger TmdCtxWrite on Account (before insert) {
  if (Trigger.new[0].Name != 'ctxWrite') return;
  void wr() { for (Account a : Trigger.new) { a.Description = 'w' + a.Name; } } wr();
}
