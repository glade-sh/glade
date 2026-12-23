public class DaLocalList {
  public static void run() {
    List<Zed__c> zs = new List<Zed__c>();
    zs.add(new Zed__c());
    zs[0].Name = 'x';
    String s = zs[0].Name;
    Integer n = zs.size();
    insert zs;
    Zed__c one = zs[0];
  }
}
