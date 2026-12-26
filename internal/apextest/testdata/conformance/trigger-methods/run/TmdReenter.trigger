trigger TmdReenter on Account (before insert) {
  if (Trigger.new[0].Name != 'reenter') return;
  Integer depth = Integer.valueOf(Trigger.new[0].AccountNumber == null ? '0' : Trigger.new[0].AccountNumber); String mine = 'd' + depth; void nest() { if (depth < 2) { insert new Account(Name = Trigger.new[0].Name, AccountNumber = '' + (depth + 1)); } } nest(); TmdUse.log += mine + Trigger.new[0].AccountNumber; Trigger.new[0].Description = mine + TmdUse.log;
}
