trigger TmdModPublic on Account (before insert) {
  if (Trigger.new[0].Name != 'modPublic') return;
  public String f() { return 'pub'; } Trigger.new[0].Description = f();
}
