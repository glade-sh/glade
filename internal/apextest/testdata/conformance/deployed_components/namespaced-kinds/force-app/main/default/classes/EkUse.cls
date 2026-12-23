public class EkUse {
  public static void run() {
    zorknb__Two__c t = new zorknb__Two__c(zorknb__X__c='a'); insert t;
    zorknb__One__c o = null;
    String s = t.zorknb__X__c;
    s = [SELECT zorkna__Val__c FROM Account].zorkna__Val__c;
    s = [SELECT zorkna__Val__c FROM EkO__c].zorkna__Val__c;
    zorknb__Md__mdt m = zorknb__Md__mdt.getInstance('a');
    zorknb__Ev__e e = new zorknb__Ev__e(); EventBus.publish(e);
  }
}
