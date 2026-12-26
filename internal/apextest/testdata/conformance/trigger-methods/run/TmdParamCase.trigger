trigger TmdParamCase on Account (before insert) {
  if (Trigger.new[0].Name != 'paramCase') return;
  String LONE = 'top'; String f(String lone) { return LONE; } Trigger.new[0].Description = f('arg') + lone;
}
