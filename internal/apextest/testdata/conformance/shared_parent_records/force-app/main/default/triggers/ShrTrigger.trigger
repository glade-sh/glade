trigger ShrTrigger on Contact (after update) {
    if (ShrTriggerRows.active) {
        List<Contact> rows = [SELECT Id, Account.Name FROM Contact WHERE Id IN :Trigger.new ORDER BY LastName];
        ShrRun.log.add(ShrRun.two(rows[0], rows[1]));
    }
}
