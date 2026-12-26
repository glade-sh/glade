trigger TmdFinalTop on Account (before insert) {
  if (Trigger.new[0].Name != 'finalTop') return;
  final String lone = 'L'; String rd() { return lone; } Trigger.new[0].Description = rd();
}
