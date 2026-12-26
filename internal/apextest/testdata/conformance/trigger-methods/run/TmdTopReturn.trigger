trigger TmdTopReturn on Account (before insert) {
  if (Trigger.new[0].Name != 'topReturn') return;
  void f() { return; } f(); Trigger.new[0].Description = 'before'; if (true) { return; } Trigger.new[0].Description = 'after';
}
