trigger TmdSoqlCallBind on Account (before insert) {
  if (Trigger.new[0].Name != 'soqlCallBind') return;
  String nm() { return 'Seed1'; } Trigger.new[0].Description = '' + [SELECT COUNT() FROM Account WHERE Name = :nm()];
}
