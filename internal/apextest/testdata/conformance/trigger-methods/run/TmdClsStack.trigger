trigger TmdClsStack on Account (before insert) {
  if (Trigger.new[0].Name != 'clsStack') return;
  
  class Box {
    void go() {
      Integer z = 1 / 0;
    }
  }
  String m;
  try {
    new Box().go();
  } catch (Exception e) {
    m = e.getStackTraceString();
  }
  Trigger.new[0].Description = m;
}
