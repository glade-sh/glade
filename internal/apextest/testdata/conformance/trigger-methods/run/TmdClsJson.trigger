trigger TmdClsJson on Account (before insert) {
  if (Trigger.new[0].Name != 'clsJson') return;
  class Box { public Integer n; public String s; } Box b = new Box(); b.n = 1; b.s = 'x'; Box c = (Box) JSON.deserialize(JSON.serialize(b), Box.class); Trigger.new[0].Description = JSON.serialize(b) + c.n + c.s;
}
