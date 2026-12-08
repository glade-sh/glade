@IsTest private class LookupDescribeFacets {
    @IsTest static void runDescribe() {
        Map<String, Schema.SObjectType> types = Schema.getGlobalDescribe();
        for (String name : new List<String>{
            'ContactPointAddress.ParentId', 'ContactPointEmail.ParentId', 'ContactPointPhone.ParentId',
            'ContactRequest.WhatId', 'ConversationEntry.ActorId', 'FeedItem.RelatedRecordId',
            'EmailMessage.FromId', 'User.DelegatedApproverId', 'AuthorizationFormConsent.RelatedRecordId',
            'PaymentGatewayProvider.ApexAdapterId', 'Account.ParentId', 'Account.Name', 'Account.AbsentControl058__c'
        }) {
            String obj = name.substringBefore('.');
            String field = name.substringAfter('.');
            Schema.SObjectType t = types.get(obj);
            Schema.SObjectField f = t == null ? null : t.getDescribe().fields.getMap().get(field);
            if (f == null) {
                System.debug('G3058/' + name + '/missing');
                continue;
            }
            Schema.DescribeFieldResult d = f.getDescribe();
            List<Object> flags = new List<Object>{d.getRelationshipOrder(), d.getRelationshipName(),
                d.isCascadeDelete(), d.isRestrictedDelete(), d.isNamePointing(), d.isIdLookup(),
                d.isGroupable(), d.isSortable(), d.isFilterable(), d.isAccessible(),
                d.isCreateable(), d.isUpdateable(), d.isNillable(), d.isPermissionable(),
                d.isDefaultedOnCreate(), d.isWriteRequiresMasterRead(), d.isCustom(),
                String.valueOf(d.getType()), String.valueOf(d.getSOAPType())};
            List<String> refs = new List<String>();
            for (Schema.SObjectType target : d.getReferenceTo()) {
                refs.add(target.getDescribe().getName());
            }
            System.debug('G3058/' + name + '/flags/' + JSON.serialize(flags));
            System.debug('G3058/' + name + '/refs/' + JSON.serialize(refs));
        }
    }
}
