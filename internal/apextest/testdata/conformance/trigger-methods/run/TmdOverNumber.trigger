trigger TmdOverNumber on Account (before insert) {
  if (Trigger.new[0].Name != 'overNumber') return;
  String f(Long a) { return 'long'; } String f(Double a) { return 'double'; } String f(Decimal a) { return 'decimal'; } Trigger.new[0].Description = f(1) + f(1L) + f(1.5) + f(1.5d);
}
