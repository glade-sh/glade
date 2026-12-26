trigger TmdClsAfter on Account (before insert) {
  if (Trigger.new[0].Name != 'clsAfter') return;
  Box b = new Box(); b.t = 'q'; Trigger.new[0].Description = b.t; public class Box { public String t; }
}
