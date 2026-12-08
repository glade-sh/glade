trigger R3G6BatchIngress on BatchApexErrorEvent (after insert) {
    List<Account> rows = new List<Account>();
    for (BatchApexErrorEvent event : Trigger.new) {
        rows.add(new Account(Name='R3G6 ingress',Description=event.Phase+':'+event.Message));
    }
    insert rows;
}
