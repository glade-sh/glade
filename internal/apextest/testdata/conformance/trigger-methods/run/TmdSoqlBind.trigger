trigger TmdSoqlBind on Account (before insert) {
  if (Trigger.new[0].Name != 'soqlBind') return;
  Integer cnt(String nm) { return [SELECT COUNT() FROM Account WHERE Name = :nm OR Name = :top]; } String top = 'Seed1'; Trigger.new[0].Description = '' + cnt('Seed2') + cnt('none');
}
