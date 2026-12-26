trigger TmdCov2 on Account (before insert) {
  if (Trigger.new[0].Name != 'cov2') return;
  
  public class Box {
    public Integer n = 1;
    public String p { get; set; }
    public Box() {
      n = 2;
    }
    public Integer used() {
      return n;
    }
    public Integer never() {
      return 0;
    }
  }
  enum Level {
    A,
    B
  }
  String auto { get; set; }
  String calc {
    get {
      return 'c';
    }
    set {
      calc = value;
    }
  }
  void multi(
    Integer a,
    Integer b
  ) {
    Integer c = a
      + b;
  }
  multi(
    1,
    2
  );
  auto = calc;
  Trigger.new[0].Description = '' + new Box().used();
}
