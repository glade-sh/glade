public class EaCall {
  public static void run() {
    List<Zed__c> zs;
    zs[0].put('a','b');
    zs[0].getSObjectType();
    zs[0].Parent__r.Name.length();
    zs[0].addError(nope);
    Map<Id, List<Zed__c>> m;
    m.get(null).size();
    m.get(null)[0].Name.length();
    Integer n = zs?.size();
    Object o = zs?.get(0);
    o = m.values()[0];
    o = zs[0].Name + zs[1].Name;
    o = zs[nope];
    o = m;
    for (Id k : m.keySet()) { }
    zs[0] = null;
    zs[0] = new Zed__c();
    zs[0] = 'x';
    zs[0]++;
  }
}
