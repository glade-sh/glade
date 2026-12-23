public class PackageUse {
  public acme.Client client;
  public static Integer two() { return 2; }
  public static Integer rows() { return [SELECT Id, acme__Code__c FROM acme__Item__c].size(); }
  public static void send() { acme.Client c = new acme.Client(); c.send(); }
}
