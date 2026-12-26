trigger TmdScopeUser on Account (before insert) {
  if (Trigger.new[0].Name != 'scopeUser') return;
  String rd() { return [SELECT COUNT() FROM Account WHERE Name LIKE 'Seed%'] + UserInfo.getUserType(); } Trigger.new[0].Description = rd();
}
