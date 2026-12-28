public class R55Tz {
  static String n(Object o) { return o == null ? '~' : String.valueOf(o); }
  static String off(TimeZone z, Datetime d) { try { return n(z.getOffset(d) / 60000); } catch (Exception e) { return 'EX ' + e.getTypeName(); } }
  static String fmt(Datetime d, String id) { try { return d.format('z;zzzz', id); } catch (Exception e) { return 'EX ' + e.getTypeName() + ':' + e.getMessage(); } }
  public static String one(String id) {
    Datetime w = Datetime.newInstanceGmt(2026, 1, 15, 12, 0, 0);
    Datetime s = Datetime.newInstanceGmt(2026, 7, 15, 12, 0, 0);
    Datetime old = Datetime.newInstanceGmt(1950, 7, 15, 12, 0, 0);
    try {
      TimeZone z = TimeZone.getTimeZone(id);
      String text = String.valueOf(z);
      return n(id) + '|' + n(z.getID()) + '|' + n(z.getDisplayName()) + '|' + off(z, w) + '|' + off(z, s) + '|' + off(z, old)
        + '|' + fmt(w, id) + '|' + fmt(s, id) + '|' + text.left(60);
    } catch (Exception e) { return n(id) + '|EX ' + e.getTypeName() + ': ' + e.getMessage(); }
  }
  public static String run(List<String> ids) {
    String out = '';
    for (String id : ids) out += one(id) + '\n';
    return out + 'END';
  }
}
