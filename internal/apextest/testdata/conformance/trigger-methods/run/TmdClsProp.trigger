trigger TmdClsProp on Account (before insert) {
  if (Trigger.new[0].Name != 'clsProp') return;
  class Box { public String p { get { return p == null ? 'none' : p; } set { p = 's' + value; } } } Box b = new Box(); String o = b.p; b.p = 'x'; Trigger.new[0].Description = o + b.p;
}
