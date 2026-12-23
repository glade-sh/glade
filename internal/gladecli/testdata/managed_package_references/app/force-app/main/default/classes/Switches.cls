public class Switches {
  public static Integer top(nslib.Dir d) { switch on d { when UP { return 1; } when DOWN { return 2; } when else { return 0; } } }
  public static Integer nested(nslib.Tool.Mode m) { switch on m { when ON { return 1; } when OFF, null { return 2; } when else { return 0; } } }
  public static Boolean isUp(nslib.Dir d) { nslib.Dir up = nslib.Dir.UP; return d == up; }
}
