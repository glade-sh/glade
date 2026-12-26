trigger TmdRetNull on Account (before insert) {
  if (Trigger.new[0].Name != 'retNull') return;
  String n() { return null; } Trigger.new[0].Description = 'x' + n();
}
