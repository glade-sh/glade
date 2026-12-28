List<String> answers = new List<String>();
for (String path : new List<String>{'TimeSheetEntryHistory.Field', 'AccountHistory.Field', 'Account.AccountSource', 'Contact.LeadSource', 'Opportunity.LeadSource', 'Case.Origin', 'Case.Reason', 'Case.Type'}) {
    Schema.SObjectType token = Schema.getGlobalDescribe().get(path.substringBefore('.'));
    List<String> entries = new List<String>();
    for (Schema.PicklistEntry entry : token.getDescribe().fields.getMap().get(path.substringAfter('.')).getDescribe().getPicklistValues()) {
        entries.add(entry.getValue());
    }
    answers.add(String.join(entries, ','));
}
System.debug('OBS|' + String.join(answers, ' / '));
