public with sharing class ProbeSelector {
    public static Map<String,Object> observe(Id parentId, Id childId, Id otherParentId) {
        Map<String,Object> row = new Map<String,Object>();
        List<Contact> unfiltered = [SELECT Id FROM Contact];
        List<Contact> ordered = [SELECT Id FROM Contact ORDER BY LastName, FirstName LIMIT 1];
        row.put('unfiltered', unfiltered.size());
        row.put('limited', ordered.size());
        row.put('selectedFirst', ordered.size() == 1 && ordered[0].Id == childId);
        row.put('allRows', [SELECT Id FROM Contact ALL ROWS].size());
        row.put('dynamic', Database.query('SELECT Id FROM Contact WHERE AccountId = :parentId').size());
        row.put('count', [SELECT COUNT() FROM Contact]);
        List<AggregateResult> grouped = [SELECT AccountId, COUNT(Id) n FROM Contact GROUP BY AccountId HAVING COUNT(Id) > 1];
        row.put('groupCount', grouped.size());
        row.put('groupN', grouped.isEmpty() ? 0 : grouped[0].get('n'));
        List<Account> parents = [SELECT Id, (SELECT Id FROM Contacts) FROM Account WHERE Id = :parentId];
        row.put('parents', parents.size());
        row.put('nested', parents.isEmpty() ? 0 : parents[0].Contacts.size());
        List<Contact> traversal = [SELECT Account.Name FROM Contact WHERE Id = :childId];
        row.put('parentName', !traversal.isEmpty() && traversal[0].Account.Name == 'Probe Parent');
        row.put('semiJoin', [SELECT Id FROM Account WHERE Id IN (SELECT AccountId FROM Contact WHERE LastName = 'Probe Match')].size());
        Id currentUser = UserInfo.getUserId();
        Set<Id> ids = new Set<Id>{parentId, childId};
        try {
            for (UserRecordAccess access : [SELECT RecordId, HasReadAccess, MaxAccessLevel FROM UserRecordAccess WHERE UserId = :currentUser AND RecordId IN :ids]) {
                String name = access.RecordId == parentId ? 'directParent' : 'directChild';
                row.put(name, new List<Object>{access.HasReadAccess, access.MaxAccessLevel});
            }
        } catch (Exception ex) {
            row.put('directError', ex.getTypeName());
        }
        try {
            for (Contact contact : [SELECT UserRecordAccess.HasReadAccess, UserRecordAccess.MaxAccessLevel FROM Contact WHERE Id = :childId]) {
                row.put('childRelationship', new List<Object>{contact.UserRecordAccess.HasReadAccess, contact.UserRecordAccess.MaxAccessLevel});
            }
            for (Account account : [SELECT UserRecordAccess.HasReadAccess, UserRecordAccess.MaxAccessLevel FROM Account WHERE Id = :parentId]) {
                row.put('parentRelationship', new List<Object>{account.UserRecordAccess.HasReadAccess, account.UserRecordAccess.MaxAccessLevel});
            }
        } catch (Exception ex) {
            row.put('relationshipError', ex.getTypeName());
        }
        Test.setFixedSearchResults(new List<Id>{childId, parentId, otherParentId});
        List<List<SObject>> results = [FIND 'Probe' IN ALL FIELDS RETURNING Account(Id), Contact(Id)];
        row.put('soslAccounts', results[0].size());
        row.put('soslContacts', results[1].size());
        try {
            row.put('suggest', Search.suggest('Probe', 'Account', new Search.SuggestionOption()).getSuggestionResults().size());
        } catch (Exception ex) {
            row.put('suggestError', ex.getTypeName());
        }
        return row;
    }
}
