public class TsgmStat {
  public static String lone;
  public static String lit = 'S';
  public static Integer cnt = 10;
  public static String get() { return '[' + lone + lit + cnt + ']'; }
  public static String write() { lone = 'w'; lit += 'w'; cnt++; return get(); }
}
