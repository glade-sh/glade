insert new List<Chronology_Note__c>{
    new Chronology_Note__c(Name='First'), new Chronology_Note__c(Name='Second'),
    new Chronology_Note__c(Name='Third')
};
List<Chronology_Note__c> audit = [SELECT Id, CreatedDate FROM Chronology_Note__c ORDER BY Id];
Id selected = [SELECT Id FROM Chronology_Note__c ORDER BY CreatedDate DESC LIMIT 1].Id;
Id low = [SELECT Id FROM Chronology_Note__c ORDER BY CreatedDate DESC, Id ASC LIMIT 1].Id;
Id high = [SELECT Id FROM Chronology_Note__c ORDER BY CreatedDate DESC, Id DESC LIMIT 1].Id;
System.assertEquals(3, audit.size());
System.assertEquals(audit[0].CreatedDate, audit[1].CreatedDate);
System.assertEquals(audit[0].CreatedDate, audit[2].CreatedDate);
System.assertEquals(audit[0].Id, low);
System.assertEquals(audit[2].Id, high);
String equalWinner = selected == low ? 'low' : selected == high ? 'high' : 'middle';
System.debug('ORDER_OBSERVATION|three=' + equalWinner);
