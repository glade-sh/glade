public class HbN01 {
  static void a(Integer n) {
    List<SObject> rows = [SELECT Id, (SELECT Id FROM Contacts WHERE AccountId IN (SELECT AccountId FROM Opportunity WHERE CampaignId IN (SELECT Id FROM Campaign LIMIT 1))) FROM Account];
    Integer zz = 'x';
  }
}
