public class DaInsertNew {
  public static void run() {
    insert new Zed__c(Name='a');
    update new List<Zed__c>{ new Zed__c() };
    Database.insert(new Zed__c());
  }
}
