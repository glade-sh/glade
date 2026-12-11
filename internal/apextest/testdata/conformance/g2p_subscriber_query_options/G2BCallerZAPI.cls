@IsTest private class G2BCallerZAPI {
    @IsTest static void helper() {
        Account seed = new Account(Name='G2 binds seed');
        insert seed;
        Id seedId = seed.Id;
        System.assert(false, 'G2B|' + G2BHelpZAPI.observe(seedId));
    }
    @IsTest static void triggerRoute() {
        Account seed = new Account(Name='G2 binds seed');
        insert seed;
        Id seedId = seed.Id;
        Contact item = new Contact(LastName='G2BTriggerZAPI', AccountId=seedId);
        insert item;
        Contact saved = [SELECT Description FROM Contact WHERE Id = :item.Id];
        System.assert(false, 'G2B|' + saved.Description);
    }
}
