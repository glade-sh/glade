public class DaAssignDyn {
  public static void run() {
    Zed__c z;
    z = Database.query('SELECT Id FROM Zed__c');
    List<Zed__c> zs;
    zs = Database.query('SELECT Id FROM Zed__c');
    SObject o;
    z = o;
    z = 'x';
    o = z;
    String s = z;
    zs = new List<SObject>();
  }
}
