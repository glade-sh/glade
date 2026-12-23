public class FaRead {
  public static void run() {
    List<Zed__c> zs;
    Map<Id, Zed__c> m;
    String s = zs[0].Parent__r.Name;
    s = zs[0].Parent__r.Gr__r.Name;
    s = m.get(null).Name;
    s = String.valueOf(zs);
    s = zs[0].Parent__r?.Name;
    Object o = zs[0].Name;
    zs[0].Name = 'a';
    zs[0].Parent__r.Name = 'a';
    zs[0] = null;
    zs[0] = 'a';
    (zs[0]).Name = 'b';
    Integer i = zs[0].Kids__r.size();
    for (Zed__c k : zs[0].Kids__r) { k.Name = 'x'; }
    for (String t : zs[0].Kids__r) { t = nope; }
    ++zs[0].Count__c;
  }
}
