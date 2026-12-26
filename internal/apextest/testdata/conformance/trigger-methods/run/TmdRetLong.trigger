trigger TmdRetLong on Account (before insert) {
  if (Trigger.new[0].Name != 'retLong') return;
  Long two() { return 2; } Trigger.new[0].Description = 'x' + two();
}
