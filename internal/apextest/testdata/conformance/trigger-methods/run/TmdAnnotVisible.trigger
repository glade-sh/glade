trigger TmdAnnotVisible on Account (before insert) {
  if (Trigger.new[0].Name != 'annotVisible') return;
  @TestVisible private String f() { return 'tv'; } Trigger.new[0].Description = f();
}
