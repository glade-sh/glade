trigger TmdTypeSys on Account (before insert) {
  if (Trigger.new[0].Name != 'typeSys') return;
  String rd(Type t) { return t.getName(); } Trigger.new[0].Description = rd(Account.class) + rd(TmdUse.Part.class);
}
