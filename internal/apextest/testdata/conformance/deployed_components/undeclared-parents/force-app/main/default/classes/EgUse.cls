public class EgUse {
  public static void run() {
    BusinessLicenseApplication b = new BusinessLicenseApplication(Kf__c='a'); insert b;
    String s = b.Kf__c;
    Zork__c z = new Zork__c(Kf__c='a'); insert z; s = z.Kf__c;
    List<SObject> l = [SELECT Kf__c FROM Zork__c];
  }
}
