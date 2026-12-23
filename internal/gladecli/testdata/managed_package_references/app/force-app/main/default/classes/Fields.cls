public class Fields {
  static Map<String, String> nslib = new Map<String, String>();
  static Integer size = nslib.size();
  static { nslib.put('a', 'b'); }
  public static Integer count { get { return nslib.size(); } }
  public static String read() { return Fields.nslib.get('a') + nslib.get('a'); }
  public class Counter { public Integer count() { return nslib.size(); } }
}
