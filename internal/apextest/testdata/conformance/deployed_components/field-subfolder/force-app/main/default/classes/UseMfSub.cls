public class UseMfSub {
  static void run(MfSub__c a) {
    a.T__c = 'x';
    a.No__c = 'x';
    List<MfSub__c> b = [SELECT T__c FROM MfSub__c];
  }
}
