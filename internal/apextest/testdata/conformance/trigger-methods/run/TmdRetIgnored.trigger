trigger TmdRetIgnored on Account (before insert) {
  if (Trigger.new[0].Name != 'retIgnored') return;
  Integer n = 0; Integer up() { n++; return n; } up(); up(); Trigger.new[0].Description = 'n' + n;
}
