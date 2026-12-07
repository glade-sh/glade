trigger ACRContactProbe on Contact (before update, after update) {
    Set<Id> recordIds = Trigger.newMap.keySet();
    Map<Id, Contact> parents = new Map<Id, Contact>([SELECT Account.Name FROM Contact WHERE Id IN :recordIds]);
    for (Contact row : Trigger.new) {
        Contact seen = parents.get(row.Id);
        String name = seen == null || seen.Account == null ? 'null' : seen.Account.Name;
        ACRProbeState.visibility.add('CONTACT_' + Trigger.operationType + ':' + name);
    }
}
