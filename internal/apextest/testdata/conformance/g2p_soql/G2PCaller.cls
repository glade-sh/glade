@IsTest
private class G2PCaller {
    @IsTest static void helperFields() {
        System.assert(false, 'G2P|' + G2PHelper.fieldsProbe());
    }
    @IsTest static void helperOptions() {
        Account seed = new Account(Name = 'G2P helper seed');
        insert seed;
        System.assert(false, 'G2P|' + G2PHelper.optionsProbe(seed.Id));
    }
    @IsTest static void triggerFields() {
        insert new Contact(LastName = 'G2PTrigger-fields');
        System.assert(false, 'G2P|' + G2PHelper.observed);
    }
    @IsTest static void triggerOptions() {
        Account seed = new Account(Name = 'G2P trigger seed');
        insert seed;
        insert new Contact(LastName = 'G2PTrigger-options', AccountId = seed.Id);
        System.assert(false, 'G2P|' + G2PHelper.observed);
    }
}
