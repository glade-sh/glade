trigger TmdRetList on Account (before insert) {
  if (Trigger.new[0].Name != 'retList') return;
  List<Account> all() { return Trigger.new; } Trigger.new[0].Description = 'n' + all().size() + all()[0].Name;
}
