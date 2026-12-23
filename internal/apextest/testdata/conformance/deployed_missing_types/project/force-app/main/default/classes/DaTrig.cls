public class DaTrig {
  public static void run() {
    for (Zed__c z : (List<Zed__c>) Trigger.new) { z.Name = 'x'; }
    Map<Id, Zed__c> old = (Map<Id, Zed__c>) Trigger.oldMap;
    old.get(null).Name = 'x';
  }
}
