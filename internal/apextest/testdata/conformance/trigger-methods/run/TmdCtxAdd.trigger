trigger TmdCtxAdd on Account (before insert) {
  if (Trigger.new[0].Name != 'ctxAdd') return;
  void bad(Account a, String m) { a.addError(m); } bad(Trigger.new[0], 'refused');
}
