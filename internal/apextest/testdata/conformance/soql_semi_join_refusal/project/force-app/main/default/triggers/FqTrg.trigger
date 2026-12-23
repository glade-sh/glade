trigger FqTrg on Account (before insert) {
    List<Contact> r = [SELECT Id FROM Contact WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a'];
    for (Account a : [SELECT Id, (SELECT Id FROM Contacts WHERE Id IN (SELECT ContactId FROM OpportunityContactRole) OR LastName = 'a') FROM Account]) { }
}
