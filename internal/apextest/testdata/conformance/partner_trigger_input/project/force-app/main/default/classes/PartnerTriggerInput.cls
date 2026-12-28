@IsTest private class PartnerTriggerInput {
    static String observe(Boolean assign, Boolean useUpsert) {
        Account initial = new Account(Name='Before');
        insert initial;
        Account stale = [SELECT Id,IsPartner FROM Account WHERE Id=:initial.Id];
        initial.IsPartner = true;
        update initial;
        stale.Name = 'Changed';
        if (assign) stale.IsPartner = false;
        if (useUpsert) {
            upsert stale;
        } else {
            update stale;
        }
        Account saved = [SELECT Name,IsPartner,Description FROM Account WHERE Id=:initial.Id];
        return saved.Name+'|'+saved.IsPartner+'|'+saved.Description;
    }
    @IsTest static void updateAssigned() { System.assert(false,observe(true,false)); }
    @IsTest static void updateSelected() { System.assert(false,observe(false,false)); }
    @IsTest static void upsertAssigned() { System.assert(false,observe(true,true)); }
    @IsTest static void upsertSelected() { System.assert(false,observe(false,true)); }
}
