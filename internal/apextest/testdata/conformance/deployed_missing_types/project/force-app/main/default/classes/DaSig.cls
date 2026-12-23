public class DaSig {
  public static Zed__c make() { return null; }
  public static List<Zed__c> many(Id x) { return null; }
  public static Map<Id, List<Zed__c>> deep() { return null; }
  public static void take(Zed__c z) { String s = z.Name; take(z); other(z); }
  public static void takes(List<Zed__c> zs, Id b, Zed__c y) { String s = zs[0].Name; y.clear(); takes(zs, b, y); }
  public static void other(String s) { take(make()); String n = make().Name; Integer c = many(null).size(); Zed__c z = make(); SObject o = make(); }
  public DaSig(Zed__c z) { }
}
