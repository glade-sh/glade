trigger TmdRetInt on Account (before insert) {
  if (Trigger.new[0].Name != 'retInt') return;
  Integer two() { return 2; } Trigger.new[0].Description = 'x' + two();
}
