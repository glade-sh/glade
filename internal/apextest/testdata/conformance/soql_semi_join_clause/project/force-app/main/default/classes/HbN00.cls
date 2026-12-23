public class HbN00 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id FROM Contact WHERE AccountId IN (SELECT AccountId FROM Opportunity WHERE CampaignId IN (SELECT Id FROM Campaign LIMIT 1))];
    Integer zz = 'x';
  }
}
