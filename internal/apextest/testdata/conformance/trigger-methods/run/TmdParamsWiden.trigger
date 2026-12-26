trigger TmdParamsWiden on Account (before insert) {
  if (Trigger.new[0].Name != 'paramsWiden') return;
  String j(Long a, Decimal b, Object c, Double d) { return a + '|' + b + '|' + c + '|' + d; } Trigger.new[0].Description = j(1, 2, 3, 4);
}
