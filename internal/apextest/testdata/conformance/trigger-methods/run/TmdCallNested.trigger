trigger TmdCallNested on Account (before insert) {
  if (Trigger.new[0].Name != 'callNested') return;
  String a() { return b() + 'a'; } String b() { return c() + 'b'; } String c() { return 'c'; } Trigger.new[0].Description = a();
}
