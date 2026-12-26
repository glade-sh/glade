trigger TmdCtxAddField on Account (before insert) {
  if (Trigger.new[0].Name != 'ctxAddField') return;
  void bad(Account a) { a.Name.addError('field refused'); } bad(Trigger.new[0]);
}
