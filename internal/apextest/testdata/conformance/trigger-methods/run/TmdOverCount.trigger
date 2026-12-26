trigger TmdOverCount on Account (before insert) {
  if (Trigger.new[0].Name != 'overCount') return;
  String f() { return 'none'; } String f(Integer a) { return 'one'; } String f(Integer a, Integer b) { return 'two'; } Trigger.new[0].Description = f() + f(1) + f(1, 2);
}
