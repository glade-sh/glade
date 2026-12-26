trigger TmdCallBefore on Account (before insert) {
  if (Trigger.new[0].Name != 'callBefore') return;
  Trigger.new[0].Description = later(1); String later(Integer n) { return 'later' + n; }
}
