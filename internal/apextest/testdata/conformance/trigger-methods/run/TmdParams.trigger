trigger TmdParams on Account (before insert) {
  if (Trigger.new[0].Name != 'params') return;
  String j(String a, Integer b, Boolean c) { return a + b + c; } Trigger.new[0].Description = j('a', 1, true);
}
