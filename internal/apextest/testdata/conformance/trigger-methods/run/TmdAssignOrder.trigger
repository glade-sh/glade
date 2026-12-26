trigger TmdAssignOrder on Account (before insert) {
  if (Trigger.new[0].Name != 'assignOrder') return;
  Integer n = 1; Integer up() { n = 10; return 1; } n = n + up(); Integer a = n; n += up(); Trigger.new[0].Description = '' + a + '|' + n;
}
