trigger G2PTrigger on Contact (before insert) {
    for (Contact probe : Trigger.new) {
        if (probe.LastName == 'G2PTrigger-fields') {
            try {
                List<SObject> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account LIMIT 5');
                G2PHelper.observed = 'rows|' + rows.size();
            } catch (Exception e) {
                G2PHelper.observed = e.getTypeName() + '|' + e.getMessage();
            }
        }
        if (probe.LastName == 'G2PTrigger-options') {
            try {
                Database.QueryOptions opts = Database.QueryOptions.builder().withExplicitNamespace(true).build();
                List<SObject> rows = Database.queryWithBinds('SELECT Id FROM Account LIMIT 1 SET OPTIONS :opts',
                    new Map<String,Object>{'opts' => opts}, AccessLevel.SYSTEM_MODE);
                G2PHelper.observed = 'rows|' + rows.size() + '|seed|' + (rows.size() == 1 && rows[0].Id == probe.AccountId);
            } catch (Exception e) {
                G2PHelper.observed = e.getTypeName() + '|' + e.getMessage();
            }
        }
    }
}
