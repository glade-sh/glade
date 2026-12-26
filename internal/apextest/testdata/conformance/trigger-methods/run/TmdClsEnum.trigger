trigger TmdClsEnum on Account (before insert) {
  if (Trigger.new[0].Name != 'clsEnum') return;
  enum Level { LOW, HIGH } Level v = Level.HIGH; String o = '' + v + v.ordinal() + Level.values().size() + Level.valueOf('LOW').name(); switch on v { when HIGH { o += 'H'; } when else { o += 'E'; } } Trigger.new[0].Description = o;
}
