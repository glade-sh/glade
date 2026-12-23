public class EaAddr {
  public static void run() {
    Account a = new Account(Name='x', Site__Street__s='a', Site__City__s='b', Good__c='g');
    insert a;
    a.Site__Street__s = 'z';
    String s = a.Site__Street__s;
    Address d = a.Site__c;
    Object o = a.Site__c;
    s = a.Site__c.getCity();
    s = a.Good__c;
    List<Account> l = [SELECT Site__c FROM Account];
    l = [SELECT Site__Street__s, Site__City__s FROM Account];
    l = [SELECT Id FROM Account WHERE Site__City__s = 'a' ORDER BY Site__Street__s];
    Schema.SObjectField f = Account.Site__c;
    f = Account.Site__City__s;
  }
}
