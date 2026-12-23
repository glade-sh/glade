public class MnUse {
  static void run(MnObj__c a) {
    a.T__c = 'x';
    a.No__c = 'x';
    List<MnObj__c> b = [SELECT T__c FROM MnObj__c];
  }
}
