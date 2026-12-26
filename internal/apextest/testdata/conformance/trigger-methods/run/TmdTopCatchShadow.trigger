trigger TmdTopCatchShadow on Account (before insert) {
  if (Trigger.new[0].Name != 'topCatchShadow') return;
  String e = 'top'; String o; try { Integer z = 1 / 0; } catch (Exception e) { o = e.getTypeName(); } Trigger.new[0].Description = o + e;
}
