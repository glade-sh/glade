public class EqUse {
  public static void run() {
    EqB__c x = new EqB__c(Name='a', Lk__c=null);
    insert x;
    Object o = x.Lk__r;
    o = x.Lk__c;
    List<EqB__c> l = [SELECT Lk__c FROM EqB__c];
    l = [SELECT Lk__r.Name FROM EqB__c];
    l = [SELECT Good__r.Name FROM EqB__c];
    Schema.SObjectField f = EqB__c.Lk__c;
  }
}
