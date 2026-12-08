@IsTest
private class LookupExtra {
    @IsTest static void runExtra() {
        Map<String,Schema.SObjectType> types = Schema.getGlobalDescribe();
        for (String key : new List<String>{'PaymentGatewayProvider.ApexAdapterId','PrivacyRTBFRequest.PolicyNameId','Account.ParentId','Account.Name','Account.GateMissing__c','CommSubscriptionConsent.EffectiveToDate','ContactPointConsent.EngagementChannelTypeId'}) {
            Schema.SObjectType typ = types.get(key.substringBefore('.'));
            Schema.SObjectField field = typ == null ? null : typ.getDescribe().fields.getMap().get(key.substringAfter('.'));
            if (field == null) {
                System.debug('EXTRA/'+key+'/missing');
                continue;
            }
            Schema.DescribeFieldResult f = field.getDescribe();
            if (key=='CommSubscriptionConsent.EffectiveToDate' || key=='ContactPointConsent.EngagementChannelTypeId') {
                List<String> refs=new List<String>();
                for (Schema.SObjectType ref : f.getReferenceTo()) refs.add(ref.getDescribe().getName());
                System.debug('FIELDDEF/'+key+'/'+JSON.serialize(new Map<String,Object>{
                    'name'=>f.getName(),'label'=>f.getLabel(),'type'=>String.valueOf(f.getType()).toLowerCase(),
                    'soapType'=>String.valueOf(f.getSOAPType()),'referenceTo'=>refs,'relationshipName'=>f.getRelationshipName(),
                    'createable'=>f.isCreateable(),'updateable'=>f.isUpdateable(),'nillable'=>f.isNillable(),
                    'filterable'=>f.isFilterable(),'sortable'=>f.isSortable(),'groupable'=>f.isGroupable(),
                    'permissionable'=>f.isPermissionable(),'length'=>f.getLength()
                }));
            }
            System.debug('EXTRA/'+key+'/flags/'+JSON.serialize(new List<Boolean>{f.isAccessible(), f.isCreateable(), f.isUpdateable(), f.isNillable(), f.isGroupable(), f.isSortable(), f.isFilterable(), f.isAggregatable(), f.isAutoNumber(), f.isCalculated(), f.isCascadeDelete(), f.isCaseSensitive(), f.isCustom(), f.isDefaultedOnCreate(), f.isDependentPicklist(), f.isDeprecatedAndHidden(), f.isEncrypted(), f.isExternalId(), f.isHtmlFormatted(), f.isIdLookup(), f.isNameField(), f.isNamePointing(), f.isPermissionable(), f.isRestrictedDelete(), f.isRestrictedPicklist(), f.isSearchPrefilterable(), f.isUnique(), f.isWriteRequiresMasterRead()}));
        }
        List<String> targets=new List<String>();
        for (Schema.SObjectType target : ContactRequest.WhatId.getDescribe().getReferenceTo()) targets.add(target.getDescribe().getName());
        System.debug('EXTRA/ContactRequest.WhatId/refs/'+JSON.serialize(targets));
    }
}
