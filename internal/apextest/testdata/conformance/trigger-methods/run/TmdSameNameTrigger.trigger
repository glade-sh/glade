trigger TmdSameNameTrigger on Account (before insert) {
  if (Trigger.new[0].Name != 'sameNameTrigger') return;
  String TmdSameNameTrigger() { return 'met'; } Trigger.new[0].Description = TmdSameNameTrigger();
}
