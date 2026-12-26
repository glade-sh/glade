trigger TmdTopBlockShadow on Account (before insert) {
  if (Trigger.new[0].Name != 'topBlockShadow') return;
  String a = 'top'; String o = a; if (true) { String a = 'in'; o += a; a += '2'; o += a; } o += a; Trigger.new[0].Description = o;
}
