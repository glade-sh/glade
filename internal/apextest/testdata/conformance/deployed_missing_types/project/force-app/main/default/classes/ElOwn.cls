public class ElOwn {
  public static void one(Zed__c z) { }
  public static void one(List<Zed__c> z) { }
  public static void obj(Object o) { }
  public static void sob(SObject o) { }
  public static void sobs(List<SObject> o) { }
  public static String str(Zed__c z, String s) { return null; }
  public ElOwn(Zed__c z) { this(z, 1); }
  public ElOwn(Zed__c z, Integer i) { }
  public static void run() {
    Zed__c z;
    List<Zed__c> zs;
    one(z);
    one(zs);
    one(null);
    one(new Account());
    obj(z);
    sob(z);
    sobs(zs);
    str(z, 1);
    str(z, 'a').length();
    str(z.Name, 'a');
    ElOwn a = new ElOwn(z);
    a = new ElOwn(z, 1);
    a = new ElOwn(z, 'x');
    a = new ElOwn(null);
    ElOwn.one(z);
    ElOwn.obj(z);
    a.nope(z);
    new List<SObject>().add(z);
    new List<Object>().addAll(zs);
    JSON.serialize(zs);
    System.assertEquals(null, z);
    System.assert(z == null, z);
    String.join(zs, ',');
    Math.max(z, 1);
    DaSig2.take(z);
    DaSig2.make();
    new DaSig2().inst(z);
    new DaSig2().giv().Name = 'x';
    new DaSig2().fld.Name = 'x';
    DaSig2.sf.Name = 'x';
    Object o = DaSig2.sf;
    o = DaSig2.sf.Name;
    DaSig2.sf.clear();
  }
}
