trigger TmdSwitchIn on Account (before insert) {
  if (Trigger.new[0].Name != 'switchIn') return;
  String rd(SObject o) { switch on o { when Contact i { return 'C' + i.LastName; } when Account a { return 'A' + a.Name; } when null { return 'N'; } when else { return 'E'; } } } Trigger.new[0].Description = rd(new Contact(LastName = 'q')) + rd(Trigger.new[0]) + rd(null) + rd(new Lead());
}
