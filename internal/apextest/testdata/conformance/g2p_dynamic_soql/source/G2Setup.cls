@IsTest private class G2SetupVERSION {
    @TestSetup static void seed() {
        {
            String observed;
        try {
            Database.query('SELECT nsq__Key__c FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
            insert new Account(Name='setup', Description=observed);
        }
        {
            String observed;
        try {
            Database.query('SELECT Name FROM Account LIMIT 1');
            observed = 'ok';
        } catch (Exception e) {
            observed = e.getTypeName() + ': ' + e.getMessage();
        }
            insert new Account(Name='setupControl', Description=observed);
        }
    }
    @IsTest static void m_setup() {
        Account record = [SELECT Description FROM Account WHERE Name='setup' LIMIT 1];
        String observed = record.Description;
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'setup', observed}}));
    }
    @IsTest static void m_setupControl() {
        Account record = [SELECT Description FROM Account WHERE Name='setupControl' LIMIT 1];
        String observed = record.Description;
        System.assert(false, 'G2|' + JSON.serialize(new List<List<String>>{new List<String>{'setupControl', observed}}));
    }
}
