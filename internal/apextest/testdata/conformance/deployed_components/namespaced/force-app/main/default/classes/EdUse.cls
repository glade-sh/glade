public class EdUse {
  public static void run() {
    Contact c = new Contact(LastName='x', zorkna__Val__c='v', Good__c='g'); insert c;
    String s = c.zorkna__Val__c;
    zorknb__Twin__c t = new zorknb__Twin__c(zorknb__Con__c=c.Id); insert t;
    s = t.zorknb__Con__r.LastName;
    List<Contact> l = [SELECT zorkna__Val__c FROM Contact];
    Object o = [SELECT zorknb__Con__r.zorkna__Val__c FROM zorknb__Twin__c];
  }
}
