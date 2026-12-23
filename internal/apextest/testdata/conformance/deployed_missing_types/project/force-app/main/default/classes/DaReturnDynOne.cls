public class DaReturnDynOne {
  public static Zed__c run() {
    if (true) { return Database.query('SELECT Id FROM Zed__c'); }
    SObject o;
    if (true) { return o; }
    if (true) { return (Zed__c) o; }
    return 'x';
  }
}
