public class FqField {
    List<Contact> a = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a'];
    static List<Contact> b = [SELECT Id FROM Contact WHERE (Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a') AND FirstName != null];
}
