@IsTest
private class ProbeInboundRows {
    private static final String address = 'inbound@example.invalid';

    @TestSetup
    static void seedAssignee() {
        insert new User(Alias = 'routeusr', Email = address, LastName = 'Probe Assignee',
                        Username = UserInfo.getOrganizationId() + '.' + DateTime.now().getTime() + '@example.invalid',
                        ProfileId = UserInfo.getProfileId(), TimeZoneSidKey = 'GMT',
                        LocaleSidKey = 'en_US', LanguageLocaleKey = 'en_US',
                        EmailEncodingKey = 'UTF-8', IsActive = true);
    }

    private static void observe(String mode) {
        User expected = [SELECT Id FROM User WHERE Email = :address AND Alias = 'routeusr'];
        if (mode != 'missing') {
            String target = mode == 'nomatch' ? 'absent' : 'routeusr';
            insert new InboundRoute__c(SetupOwnerId = UserInfo.getOrganizationId(),
                                       Enabled__c = true, AssigneeAlias__c = target);
        }
        if (mode == 'override') {
            insert new InboundRoute__c(SetupOwnerId = UserInfo.getUserId(), Enabled__c = false);
        }

        Messaging.InboundEmail inbound = new Messaging.InboundEmail();
        inbound.subject = 'Probe work item';
        Messaging.InboundEnvelope envelope = new Messaging.InboundEnvelope();
        envelope.toAddress = address;
        ProbeInboundHandler handler = new ProbeInboundHandler();
        Messaging.InboundEmailResult result = handler.handleInboundEmail(inbound, envelope);

        List<Task> saved = [SELECT Subject, OwnerId FROM Task WHERE Subject = 'Probe work item'];
        Integer settings = [SELECT count() FROM InboundRoute__c];
        Messaging.InboundEmailResult fresh = new Messaging.InboundEmailResult();
        String row = mode + '|' + settings + '|' + handler.enabled + '|' + handler.assigneeAlias
                   + '|' + handler.matches + '|' + (handler.selected == expected.Id)
                   + '|' + handler.saveStatus + '|' + fresh.success + '|' + result.success
                   + '|' + saved.size() + '|' + (saved.size() == 1 && saved[0].OwnerId == expected.Id);
        System.assert(false, 'INBOUND_ROW|' + row + '|END');
    }

    @IsTest static void enabledRoute() { observe('enabled'); }
    @IsTest static void missingRoute() { observe('missing'); }
    @IsTest static void disabledOverride() { observe('override'); }
    @IsTest static void missingAssignee() { observe('nomatch'); }
}
