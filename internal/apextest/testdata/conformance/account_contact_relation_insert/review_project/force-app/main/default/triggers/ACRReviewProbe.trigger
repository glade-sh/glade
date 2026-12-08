trigger ACRReviewProbe on AccountContactRelation (before insert, after insert, before update, after update, before delete, after delete) {
    List<AccountContactRelation> rows = Trigger.isDelete ? Trigger.old : Trigger.new;
    Set<Id> contactIds = new Set<Id>();
    for (AccountContactRelation row : rows) {
        contactIds.add(row.ContactId);
    }
    Map<Id, Contact> parents = new Map<Id, Contact>([SELECT LastName, Account.Name FROM Contact WHERE Id IN :contactIds]);
    for (AccountContactRelation row : rows) {
        Contact parent = parents.get(row.ContactId);
        String name = parent == null || parent.Account == null ? 'null' : parent.Account.Name;
        ACRProbeState.events.add(String.valueOf(Trigger.operationType) + ':' + row.IsDirect);
        ACRProbeState.visibility.add(String.valueOf(Trigger.operationType) + ':' + row.IsDirect + ':' + name);
        if (Trigger.isInsert && Trigger.isAfter && parent != null && parent.LastName == 'ThrowFromRelationship') {
            throw new ACRProbeState.ThrownException('Intentional relationship trigger failure');
        }
    }
}
