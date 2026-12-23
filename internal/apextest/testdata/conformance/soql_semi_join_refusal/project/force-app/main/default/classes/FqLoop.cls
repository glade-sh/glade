public class FqLoop {
    void a() {
        for (Contact c : [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a']) { }
        for (List<Account> c : [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a') FROM Account]) { }
    }
}
