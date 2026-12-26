trigger ParEventTrigger on ParEvent__e (after insert) {
    ParEvent__e event = Trigger.new[0];
    ParSeen.rows.add('event: CreatedById ' + (event.CreatedById == null ? 'null' : 'Id') + ' Text__c ' + (event.Text__c == null ? 'null' : 'Id'));
    try {
        ParSeen.rows.add('getSObject: ' + (event.getSObject('CreatedBy') == null ? 'null' : 'record'));
    } catch (Exception e) {
        ParSeen.rows.add('getSObject: ' + e.getTypeName() + ' ' + e.getMessage());
    }
    ParSeen.rows.add('CreatedBy.Name: ' + ParEventTyped.read(event));
    Contact made = new Contact(Id = event.Text__c, AccountId = [SELECT AccountId FROM Contact WHERE Id = :event.Text__c].AccountId);
    ParSeen.rows.add('contact made from the event: ' + ParRead.one(made, 'Account'));
}
