global class ProbeInboundHandler implements Messaging.InboundEmailHandler {
    public Boolean enabled;
    public String assigneeAlias;
    public Integer matches;
    public Id selected;
    public String saveStatus = 'unattempted';

    global Messaging.InboundEmailResult handleInboundEmail(Messaging.InboundEmail inbound,
                                                           Messaging.InboundEnvelope envelope) {
        Messaging.InboundEmailResult result = new Messaging.InboundEmailResult();
        result.success = false;
        InboundRoute__c route = InboundRoute__c.getInstance();
        if (route != null) {
            enabled = route.Enabled__c;
            assigneeAlias = route.AssigneeAlias__c;
        }
        if (enabled != true) {
            return result;
        }
        String address = envelope.toAddress;
        List<User> users = [SELECT Id FROM User
                            WHERE IsActive = true AND Email = :address AND Alias = :assigneeAlias];
        matches = users.size();
        if (matches != 1) {
            return result;
        }
        selected = users[0].Id;
        try {
            insert new Task(Subject = inbound.subject, OwnerId = selected,
                            Status = 'Not Started', Priority = 'Normal');
            saveStatus = 'inserted';
            result.success = true;
        } catch (DmlException ex) {
            saveStatus = String.valueOf(ex.getDmlStatusCode(0));
        }
        return result;
    }
}
