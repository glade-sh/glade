global class DupSelProbe67 {
    // Follow-up 9 probe (set_options_duplicate_field), saved at 67.0:
    // same three default-mode observations as DupSelProbe62. Zero
    // Database.QueryOptions references so it compiles at saved API 67
    // regardless of the SET OPTIONS surface.
    global static String dupDefault() {
        List<sObject> rows = Database.query('SELECT Pick__c, gladens004__Pick__c FROM DupSel__c');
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
