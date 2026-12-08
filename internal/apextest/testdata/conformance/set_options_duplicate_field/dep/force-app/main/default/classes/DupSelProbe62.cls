global class DupSelProbe62 {
    // Follow-up 9 probe (set_options_duplicate_field), saved at 62.0: the
    // default-mode (package-precedence) duplicate-field observations. The
    // query is dynamic so the answer is a runtime observation, not a
    // compile one; zero Database.QueryOptions references so this class
    // compiles at saved API 62 regardless of the SET OPTIONS surface.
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
