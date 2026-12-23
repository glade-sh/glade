public class EdCmp {
  public static void run() {
    Zed__c z;
    Zed__c y;
    Boolean a = z == y;
    Boolean b = z == 'x';
    Boolean c = z != 1;
    Boolean d = z === y;
    Integer e = z + 1;
    Integer f = -z;
    Boolean g = !z;
    Boolean h = z && true;
    Object i = true ? z : null;
    Object j = true ? z : y;
    String k = true ? 'a' : z;
    Object l = z ?? y;
    String s = 'a' + z;
    String t = z + 'a' + z.Name;
    if (z) { }
    while (z) { }
    Integer u = z < y ? 1 : 2;
    s += z;
    Boolean v = z == null || z.Id == null;
    List<Zed__c> zs;
    Boolean w = zs == null;
  }
}
