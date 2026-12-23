public class EbUse {
  public static void run() {
    EbOwn__c z = new EbOwn__c(Name='x', Good__c='g');
    insert z;
    String s = z.Good__c;
    s = [SELECT Good__c FROM EbOwn__c].Good__c;
    Object o = z.Site__c;
  }
}
