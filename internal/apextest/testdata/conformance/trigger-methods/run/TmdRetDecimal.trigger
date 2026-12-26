trigger TmdRetDecimal on Account (before insert) {
  if (Trigger.new[0].Name != 'retDecimal') return;
  Decimal two() { return 2; } Trigger.new[0].Description = 'x' + two();
}
