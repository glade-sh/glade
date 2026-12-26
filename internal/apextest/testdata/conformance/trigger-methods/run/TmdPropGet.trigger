trigger TmdPropGet on Account (before insert) {
  if (Trigger.new[0].Name != 'propGet') return;
  String p { get { return 'g' + Trigger.new[0].Name; } } Trigger.new[0].Description = p + p.length();
}
