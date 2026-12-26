trigger TmdSameNameVar on Account (before insert) {
  if (Trigger.new[0].Name != 'sameNameVar') return;
  String f = 'var'; String f() { return 'met'; } Trigger.new[0].Description = f + f();
}
