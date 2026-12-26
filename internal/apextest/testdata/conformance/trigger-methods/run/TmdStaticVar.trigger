trigger TmdStaticVar on Account (before insert) {
  if (Trigger.new[0].Name != 'staticVar') return;
  static Integer n = 0; void up() { n++; } up(); up(); Trigger.new[0].Description = '' + n;
}
