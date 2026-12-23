public class DaLocalNew {
  public static void run() {
    Zed__c z = new Zed__c(Name='a', Other__c=UserInfo.nope());
    z.put('Name','b');
    insert z;
    id i = z.Id;
  }
}
