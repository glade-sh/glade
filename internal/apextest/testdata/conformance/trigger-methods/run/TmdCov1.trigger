trigger TmdCov1 on Account (before insert) {
  if (Trigger.new[0].Name != 'cov1') return;
  
  Integer n = 0;
  String unused;
  static Integer s = 1;
  void used(Integer p) {
    n += p;
    if (p > 5) {
      n = 0;
    }
  }

  Integer never() {
    Integer q = 1;
    return q;
  }

  Boolean yes() { return true; }
  Boolean no() { return false; }

  used(1);
  if (yes()) {
    used(2);
  } else {
    never();
  }
  Trigger.new[0].Description = '' + n;
}
