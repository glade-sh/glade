public class UseMfTop {
  static void run(MfTop__c a) {
    a.T__c = 'x';
    a.No__c = 'x';
    List<MfTop__c> b = [SELECT T__c FROM MfTop__c];
  }
}
