public class HySosl {
  static void go() {
    List<List<SObject>> a = [FIND 'acme' RETURNING Account(Id, Missing__c), Missing__c(Id)];
    List<List<SObject>> b = [FIND 'acme' RETURNING Missing__c(Id), Account(Id, Missing__c)];
  }
}
