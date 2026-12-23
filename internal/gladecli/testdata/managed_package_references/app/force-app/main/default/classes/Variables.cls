public class Variables {
  public static Integer local() {
    Integer before = nslib.Tool.one();
    Map<String, String> nslib = new Map<String, String>{ 'a' => 'b' };
    if (nslib.isEmpty()) return 0;
    for (String key : nslib.keySet()) { before += nslib.get(key).length(); }
    return before + (nslib.size());
  }
  public static Integer parameter(List<String> nslib) { return nslib.size(); }
  public static Integer loop(List<String> names) {
    Integer total = 0;
    for (String nslib : names) { total += nslib.length(); }
    return total;
  }
  public static String caught() {
    try { throw new IllegalArgumentException('x'); } catch (Exception nslib) { return nslib.getMessage(); }
  }
  public static nslib.Tool.Inner typeBeside(List<Object> nslib) {
    Object item = new nslib.Tool.Inner();
    List<nslib.Tool.Inner> items = new List<nslib.Tool.Inner>{ (nslib.Tool.Inner) item };
    return nslib.isEmpty() ? items[0] : null;
  }
}
