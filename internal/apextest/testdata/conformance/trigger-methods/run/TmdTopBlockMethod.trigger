trigger TmdTopBlockMethod on Account (before insert) {
  if (Trigger.new[0].Name != 'topBlockMethod') return;
  String a = 'top'; String get() { return a; } void put(String v) { a = v; } String o = ''; if (true) { String a = 'in'; put('w'); o += a + get(); a = 'x'; o += get(); } Trigger.new[0].Description = o + a;
}
