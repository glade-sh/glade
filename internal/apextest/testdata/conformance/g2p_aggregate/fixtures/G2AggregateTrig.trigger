trigger G2AggregateTrig{{api}} on Account (after insert) {
    for (Account row : Trigger.new) {
        if (row.Name == 'G2_trigger_{{api}}') {
            List<Account> rows = [SELECT Id, (SELECT Id FROM Contacts), (SELECT Id FROM Opportunities) FROM Account WHERE Id = null];
            break;
        }
    }
}
