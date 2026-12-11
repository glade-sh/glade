@IsTest private class G2BDirectZAPI {
    @IsTest static void saved() {
        Account seed = new Account(Name='G2 binds seed');
        insert seed;
        Id seedId = seed.Id;
        List<String> notes = new List<String>();
        for (String mode : new List<String>{'plain', 'nullOption', 'explicitTrue'}) {
            try {
                String q = 'SELECT Id FROM Account LIMIT 1';
                Map<String, Object> binds = new Map<String, Object>();
                if (mode != 'plain') {
                    q += ' SET OPTIONS :opts';
                    Database.QueryOptions opts;
                    if (mode == 'explicitTrue') {
                        opts = Database.QueryOptions.builder().withExplicitNamespace(true).build();
                    }
                    binds.put('opts', opts);
                }
                List<SObject> hits = Database.queryWithBinds(q, binds, AccessLevel.SYSTEM_MODE);
                notes.add('size=' + hits.size() + ',seededId=' + (hits.size() == 1 && hits[0].Id == seedId));
            } catch (Exception e) {
                notes.add(e.getTypeName() + '|' + e.getMessage());
            }
        }
        System.assert(false, 'G2B|' + JSON.serialize(notes));
    }
}
