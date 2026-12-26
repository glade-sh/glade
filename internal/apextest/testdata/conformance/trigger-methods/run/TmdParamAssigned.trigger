trigger TmdParamAssigned on Account (before insert) {
  if (Trigger.new[0].Name != 'paramAssigned') return;
  Integer v = 1; Integer f(Integer p) { p += 5; return p; } Integer w = f(v); Trigger.new[0].Description = '' + v + w;
}
