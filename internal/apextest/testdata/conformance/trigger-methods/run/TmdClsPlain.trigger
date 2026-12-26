trigger TmdClsPlain on Account (before insert) {
  if (Trigger.new[0].Name != 'clsPlain') return;
  class Box { Integer n; Box(Integer n) { this.n = n; } Integer twice() { return n * 2; } } Box b = new Box(4); Trigger.new[0].Description = '' + b.twice() + b.n;
}
