trigger TmdPropShadow on Account (before insert) {
  if (Trigger.new[0].Name != 'propShadow') return;
  String p { get { return 'top'; } } String f() { String p = 'loc'; return p; } Trigger.new[0].Description = f() + p;
}
