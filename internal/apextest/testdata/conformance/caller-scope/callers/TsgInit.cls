public class TsgInit {
  public static String lone;
  public static String copy = 'c:' + lone;
  public static String seen;
  static { seen = 'b:' + lone; lone = 'B'; }
  public static String all() { return copy + '|' + seen + '|' + lone; }
}
