trigger TmdParamFinal on Account (before insert) {
  if (Trigger.new[0].Name != 'paramFinal') return;
  String f(final String p) { return p + p; } Trigger.new[0].Description = f('q');
}
