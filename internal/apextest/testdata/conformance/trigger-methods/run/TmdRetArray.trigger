trigger TmdRetArray on Account (before insert) {
  if (Trigger.new[0].Name != 'retArray') return;
  Account[] all() { return Trigger.new; } Trigger.new[0].Description = 'n' + all().size() + all().get(0).Name;
}
