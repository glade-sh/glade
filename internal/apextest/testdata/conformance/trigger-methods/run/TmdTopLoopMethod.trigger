trigger TmdTopLoopMethod on Account (before insert) {
  if (Trigger.new[0].Name != 'topLoopMethod') return;
  Integer i = 9; Integer get() { return i; } String o = ''; for (Integer i = 0; i < 2; i++) { o += get(); o += i; } Trigger.new[0].Description = o;
}
