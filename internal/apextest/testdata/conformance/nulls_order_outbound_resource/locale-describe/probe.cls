@IsTest private class OutboundLocaleDescribeProbe {
    @IsTest static void observe() {
        User actor = new User(
            Alias='outbound', Email='describe-locale@example.invalid', LastName='Locale',
            Username='describe-locale-' + UserInfo.getOrganizationId() + '@example.invalid',
            ProfileId=UserInfo.getProfileId(), TimeZoneSidKey='Europe/Paris',
            LocaleSidKey='fr_FR', EmailEncodingKey='UTF-8', LanguageLocaleKey='fr'
        );
        insert actor;
        System.runAs(actor) {
            Schema.SObjectType token = Schema.getGlobalDescribe().get('OutboundEngmtContentRsrc');
            Boolean resource = token != null && token.getDescribe().fields.getMap().containsKey('ResourceReferenceRecordId');
            Boolean target = token != null && token.getDescribe().fields.getMap().containsKey('TargetReferenceRecordId');
            System.assert(false, 'FIELD-MAP|' + resource + '|' + target);
        }
    }
}
