trigger TmdOverList on Account (before insert) {
  if (Trigger.new[0].Name != 'overList') return;
  String f(List<Account> a) { return 'acc'; } String f(List<Contact> a) { return 'con'; } Trigger.new[0].Description = f(Trigger.new) + f(new List<Contact>());
}
