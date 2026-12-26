trigger TmdOverSobject on Account (before insert) {
  if (Trigger.new[0].Name != 'overSobject') return;
  String f(SObject a) { return 'sobj'; } String f(Account a) { return 'acc'; } SObject s = Trigger.new[0]; Trigger.new[0].Description = f(s) + f(Trigger.new[0]) + f(new Contact());
}
