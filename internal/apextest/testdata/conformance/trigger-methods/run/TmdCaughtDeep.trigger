trigger TmdCaughtDeep on Account (before insert) {
  if (Trigger.new[0].Name != 'caughtDeep') return;
  
  void three() {
    Integer z = 1 / 0;
  }
  void two() {
    three();
  }
  static void one() {
    two();
  }
  String m;
  try {
    one();
  } catch (Exception e) {
    m = e.getStackTraceString();
  }
  Trigger.new[0].Description = m;
}
