trigger TmdCov4 on Account (before insert) {
  if (Trigger.new[0].Name != 'cov4') return;
  String log = '',
    other = 'o';
  void multi(
    Integer a,
    Integer b
  ) {
    Integer c = a
      + b;
    log += c;
  }
  private static String oneLine() { return 'x'; }
  @TestVisible
  private Integer annotated() {
    return 1;
  }
  Integer recursive(Integer n) {
    if (n == 0) {
      return 0;
    }
    return recursive(n - 1);
  }
  void empty() { }
  void emptyLines() {
  }
  void neverEmpty() { }
  void thrower() {
    try {
      Integer z = 1 / 0;
      log += 'no';
    } catch (Exception e) {
      log += 'c';
    } finally {
      log += 'f';
    }
  }
  multi(
    1,
    2
  );
  empty(); emptyLines();
  thrower();
  Trigger.new[0].Description = log + oneLine() + annotated() + recursive(2);
}
