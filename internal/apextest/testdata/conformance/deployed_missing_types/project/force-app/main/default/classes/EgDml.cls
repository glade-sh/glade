public class EgDml {
  public static void run() {
    Zed__c z;
    List<Zed__c> zs;
    merge z z;
    merge z zs;
    Account a;
    merge a z;
    upsert z Zed__c.Ext__c;
    upsert zs Ext__c;
    upsert z;
    undelete zs;
    insert as user z;
    delete zs[0];
    insert new List<Zed__c>{ z };
    insert (List<SObject>) zs;
    insert new List<SObject>{ z };
    Map<Id, Zed__c> m;
    update m.values();
    update m.get(null);
    insert z.Kids__r;
    Database.insert(zs, false);
    Database.update(z);
    Database.insert(new Zed__c());
    Database.SaveResult r = Database.insert(z);
    Database.merge(z, z);
    Approval.lock(z);
  }
}
