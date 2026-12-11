trigger U0083AfterCommitMarker on U0083AfterCommit__e (after insert) {
    List<Account> markers = new List<Account>();
    for (U0083AfterCommit__e event : Trigger.new) {
        markers.add(new Account(Name = 'U0083 AfterCommit ' + event.Token__c));
    }
    insert markers;
}
