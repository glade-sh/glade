@IsTest
private class DeveloperPicklistTest {
    @IsTest static void entries() {
        Map<String, List<Object>> observed = new Map<String, List<Object>>();
        for (String key : new List<String>{
            'Account.AccountSource',
            'AccountCleanInfo.CompanyStatusDataDotCom',
            'AccountCleanInfo.Industry',
            'AccountCleanInfo.Ownership',
            'AccountShare.RowCause',
            'Case.Origin',
            'Case.Reason',
            'Case.Type',
            'ConsumptionScheduleShare.RowCause',
            'Contact.BuyerAttributes',
            'Contact.ContactSource',
            'Contact.LeadSource',
            'ContactCleanInfo.ContactStatusDataDotCom',
            'Opportunity.LeadSource'
        }) {
            String objectName = key.substringBefore('.');
            String fieldName = key.substringAfter('.');
            Schema.SObjectField token = Schema.getGlobalDescribe().get(objectName).getDescribe().fields.getMap().get(fieldName);
            List<Object> entries = new List<Object>();
            if (token != null) {
                for (Schema.PicklistEntry entry : token.getDescribe().getPicklistValues()) {
                    entries.add(new List<Object>{entry.getValue(), entry.getLabel(), entry.isActive(), entry.isDefaultValue()});
                }
            }
            observed.put(key, entries);
        }
        System.assert(false, 'OBS|' + JSON.serialize(observed));
    }
}
