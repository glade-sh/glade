trigger TmdClassBack on Account (before insert) {
  if (Trigger.new[0].Name != 'classBack') return;
  String viaClass() { return new TmdUse(6).twice() + ''; } Trigger.new[0].Description = viaClass() + TmdUse.seen();
}
