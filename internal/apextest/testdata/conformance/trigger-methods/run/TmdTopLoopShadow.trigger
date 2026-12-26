trigger TmdTopLoopShadow on Account (before insert) {
  if (Trigger.new[0].Name != 'topLoopShadow') return;
  Integer i = 9; String s = 'S'; String o = ''; for (Integer i = 0; i < 2; i++) { o += i; } for (String s : new List<String>{ 'a', 'b' }) { o += s; } o += i + s; Trigger.new[0].Description = o;
}
