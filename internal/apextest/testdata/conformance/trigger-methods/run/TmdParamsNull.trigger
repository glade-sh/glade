trigger TmdParamsNull on Account (before insert) {
  if (Trigger.new[0].Name != 'paramsNull') return;
  String j(Integer a, Account b) { return a + '|' + b; } Trigger.new[0].Description = j(null, null);
}
