@IsTest private class PickMembers67Test {
    private static void members(String name, List<String> fields) {
        Map<String, Schema.SObjectField> tokens = Schema.getGlobalDescribe().get(name).getDescribe().fields.getMap();
        List<String> types = new List<String>();
        for (String f : fields) {
            Schema.SObjectField token = tokens.get(f);
            types.add(token == null ? 'absent' : String.valueOf(token.getDescribe().getType()));
        }
        System.assert(false, 'OBS|' + JSON.serialize(types));
    }
    @IsTest static void AccountFields() { members('Account',new List<String>{'Division','BillingStateCode','BillingCountryCode','ShippingStateCode','ShippingCountryCode'}); }
    @IsTest static void CaseFields() { members('Case',new List<String>{'Division'}); }
    @IsTest static void ContactFields() { members('Contact',new List<String>{'Division','DepartmentGroup','TitleType','MailingStateCode','MailingCountryCode','OtherStateCode','OtherCountryCode','Pronouns','GenderIdentity','BuyerAttributes','ContactSource'}); }
    @IsTest static void AccountCleanInfoFields() { members('AccountCleanInfo',new List<String>{'CurrencyIsoCode'}); }
    @IsTest static void ContactCleanInfoFields() { members('ContactCleanInfo',new List<String>{'CurrencyIsoCode'}); }
    @IsTest static void OpportunityFields() { members('Opportunity',new List<String>{'Division'}); }
    @IsTest static void LeadFields() { members('Lead',new List<String>{'Division','StateCode','CountryCode','Pronouns','GenderIdentity'}); }
    @IsTest static void AccountShareTail() { List<Schema.PicklistEntry> entries = Schema.getGlobalDescribe().get('AccountShare').getDescribe().fields.getMap().get('RowCause').getDescribe().getPicklistValues(); List<Object> last = new List<Object>(); for (Integer i=30; i<entries.size(); i++) { Schema.PicklistEntry e = entries[i]; last.add(new List<Object>{e.getValue(),e.getLabel(),e.isActive(),e.isDefaultValue()}); } System.assert(false, 'OBS|' + JSON.serialize(last)); }
    @IsTest static void ConsumptionScheduleShareTail() { List<Schema.PicklistEntry> entries = Schema.getGlobalDescribe().get('ConsumptionScheduleShare').getDescribe().fields.getMap().get('RowCause').getDescribe().getPicklistValues(); List<Object> last = new List<Object>(); for (Integer i=30; i<entries.size(); i++) { Schema.PicklistEntry e = entries[i]; last.add(new List<Object>{e.getValue(),e.getLabel(),e.isActive(),e.isDefaultValue()}); } System.assert(false, 'OBS|' + JSON.serialize(last)); }
}
