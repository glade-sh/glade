trigger TmdRecursionLocal on Account (before insert) {
  if (Trigger.new[0].Name != 'recursionLocal') return;
  String down(Integer n) { String mine = 'm' + n; if (n > 0) { down(n - 1); } return mine; } Trigger.new[0].Description = down(3);
}
