trigger TmdShortCircuit on Account (before insert) {
  if (Trigger.new[0].Name != 'shortCircuit') return;
  Integer n = 0; Boolean t() { n++; return true; } Boolean x = t() || t(); Boolean y = !t() && t(); Trigger.new[0].Description = '' + n + x + y;
}
