trigger U0083ImmediatelyMarker on U0083Immediately__e (after insert) {
    List<Account> markers = new List<Account>();
    for (U0083Immediately__e event : Trigger.new) {
        markers.add(new Account(Name = 'U0083 Immediately ' + event.Token__c));
    }
    insert markers;
}
