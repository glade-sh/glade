public class EcUse {
  public static void run() {
    BusinessLicenseApplication b = new BusinessLicenseApplication(AppliedDate=DateTime.now()); insert b;
    String s = b.Category;
    Id i = Schema.SObjectType.BusinessLicenseApplication.getRecordTypeInfosByDeveloperName().get('Rta').getRecordTypeId();
    Zork__c z = new Zork__c(Name='a'); insert z;
    s = z.Name;
    EcOk__c k = new EcOk__c(P__c='x'); insert k; s = k.P__c;
    List<SObject> l = [SELECT Id FROM Zork__c];
    l = [SELECT Id FROM BusinessLicenseApplication];
  }
}
