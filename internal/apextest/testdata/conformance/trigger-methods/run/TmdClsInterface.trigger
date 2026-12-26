trigger TmdClsInterface on Account (before insert) {
  if (Trigger.new[0].Name != 'clsInterface') return;
  interface Say { String hi(String n); } class Loud implements Say { public String hi(String n) { return n.toUpperCase(); } } Say s = new Loud(); Trigger.new[0].Description = s.hi('abc');
}
