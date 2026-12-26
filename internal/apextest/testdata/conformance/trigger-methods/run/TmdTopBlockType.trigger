trigger TmdTopBlockType on Account (before insert) {
  if (Trigger.new[0].Name != 'topBlockType') return;
  String a = 'top'; String o = ''; if (true) { Integer a = 1; a++; o += a; } { List<String> a = new List<String>{ 'z' }; o += a.size(); } o += a; Trigger.new[0].Description = o;
}
