@IsTest
private class DescribedUserProbeTest {
    @IsTest static void observe() {
        Account a = new Account(Name = 'Synthetic'); insert a;
        insert new Contact(LastName = 'Synthetic', AccountId = a.Id);
        insert new Opportunity(Name = 'Synthetic', StageName = 'Prospecting', CloseDate = Date.newInstance(2026, 1, 1));
        System.assert(false, 'OBS|' + JSON.serialize(DescribedUserProbe.observe()));
    }
}
