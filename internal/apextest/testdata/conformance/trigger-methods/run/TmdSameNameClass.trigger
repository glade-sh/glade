trigger TmdSameNameClass on Account (before insert) {
  if (Trigger.new[0].Name != 'sameNameClass') return;
  String TmdUse() { return 'met'; } Trigger.new[0].Description = TmdUse() + new TmdUse(1).twice();
}
