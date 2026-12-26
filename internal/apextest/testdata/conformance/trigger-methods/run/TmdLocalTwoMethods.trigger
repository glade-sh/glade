trigger TmdLocalTwoMethods on Account (before insert) {
  if (Trigger.new[0].Name != 'localTwoMethods') return;
  String a() { String t = 'a'; return t; } String b() { String t = 'b'; return t + a(); } String t = 't'; Trigger.new[0].Description = b() + t;
}
