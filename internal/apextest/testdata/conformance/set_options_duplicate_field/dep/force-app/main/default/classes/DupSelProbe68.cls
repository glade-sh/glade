global class DupSelProbe68 {
    // Follow-up 9 probe (set_options_duplicate_field), saved at 68.0: the
    // three default-mode observations plus the explicit false leg (SET
    // OPTIONS bound with Database.QueryOptions.explicitNamespace=false,
    // which the Apex Developer Guide documents as matching the unset
    // default).
    global static String dupDefault() {
        List<sObject> rows = Database.query('SELECT Pick__c, gladens004__Pick__c FROM DupSel__c');
        return 'ROWS=' + rows.size();
    }
    global static String dupExplicitFalse() {
        Database.QueryOptions opts = Database.QueryOptions.builder().withExplicitNamespace(false).build();
        List<sObject> rows = Database.queryWithBinds(
            'SELECT Pick__c, gladens004__Pick__c FROM DupSel__c SET OPTIONS :opts',
            new Map<String, Object>{'opts' => opts},
            AccessLevel.SYSTEM_MODE);
        return 'ROWS=' + rows.size();
    }
    global static String controlUnqualified() {
        List<sObject> rows = Database.query('SELECT Pick__c FROM DupSel__c');
        return 'ROWS=' + rows.size();
    }
    global static String controlQualified() {
        List<sObject> rows = Database.query('SELECT gladens004__Pick__c FROM DupSel__c');
        return 'ROWS=' + rows.size();
    }
}
