trigger TmdModPrivate on Account (before insert) {
  if (Trigger.new[0].Name != 'modPrivate') return;
  private String f() { return 'pri'; } Trigger.new[0].Description = f();
}
