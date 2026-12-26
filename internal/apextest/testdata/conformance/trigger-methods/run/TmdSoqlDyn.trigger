trigger TmdSoqlDyn on Account (before insert) {
  if (Trigger.new[0].Name != 'soqlDyn') return;
  Integer cnt(String nm) { return Database.countQuery('SELECT COUNT() FROM Account WHERE Name = :nm OR Name = :top'); } String top = 'Seed1'; Trigger.new[0].Description = '' + cnt('Seed2');
}
