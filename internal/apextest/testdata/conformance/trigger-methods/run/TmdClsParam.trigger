trigger TmdClsParam on Account (before insert) {
  if (Trigger.new[0].Name != 'clsParam') return;
  class Box { Integer n = 1; } void up(Box b) { b.n++; } Box mk() { return new Box(); } Box b = mk(); up(b); up(b); Trigger.new[0].Description = '' + b.n;
}
