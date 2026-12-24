trigger TsgLead on Lead (before insert) {
  for (Lead row : Trigger.new) { row.Description = TsgStat.getLone() + '|' + TsgStat.getLit(); }
}
