trigger TmdSafeNav on Account (before insert) {
  if (Trigger.new[0].Name != 'safeNav') return;
  Account no() { return null; } Trigger.new[0].Description = 's' + no()?.Name;
}
