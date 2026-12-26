trigger TmdSoqlRet on Account (before insert) {
  if (Trigger.new[0].Name != 'soqlRet') return;
  List<Account> q() { return [SELECT Name FROM Account WHERE Name LIKE 'Seed%' ORDER BY Name]; } Trigger.new[0].Description = q()[1].Name + q().size();
}
