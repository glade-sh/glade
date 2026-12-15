@IsTest
private class G2PDirect {
    private static String probe(String query, String mode) {
        try {
            List<SObject> rows;
            if (mode == 'system') {
                rows = Database.query(query, AccessLevel.SYSTEM_MODE);
            } else if (mode == 'user') {
                rows = Database.query(query, AccessLevel.USER_MODE);
            } else {
                rows = Database.query(query);
            }
            return 'rows|' + rows.size();
        } catch (Exception e) {
            return e.getTypeName() + '|' + e.getMessage();
        }
    }

    @IsTest static void fieldContact() {
        System.assert(false, 'G2P|' + probe('SELECT FIELDS(STANDARD) FROM Contact LIMIT 5', null));
    }
    @IsTest static void fieldDifferentLimit() {
        System.assert(false, 'G2P|' + probe('SELECT FIELDS(STANDARD) FROM Account LIMIT 2', null));
    }
    @IsTest static void fieldNoLimit() {
        System.assert(false, 'G2P|' + probe('SELECT FIELDS(STANDARD) FROM Account', null));
    }
    @IsTest static void fieldProjection() {
        System.assert(false, 'G2P|' + probe('SELECT FIELDS(STANDARD), Id FROM Account LIMIT 5', null));
    }
    @IsTest static void fieldFilter() {
        System.assert(false, 'G2P|' + probe('SELECT FIELDS(STANDARD) FROM Account WHERE Name != null LIMIT 5', null));
    }
    @IsTest static void fieldSemiJoin() {
        System.assert(false, 'G2P|' + probe('SELECT FIELDS(STANDARD) FROM Account WHERE Id IN (SELECT AccountId FROM Contact) LIMIT 5', null));
    }
    @IsTest static void fieldSystem() {
        System.assert(false, 'G2P|' + probe('SELECT FIELDS(STANDARD) FROM Account LIMIT 5', 'system'));
    }
    @IsTest static void fieldUser() {
        System.assert(false, 'G2P|' + probe('SELECT FIELDS(STANDARD) FROM Account LIMIT 5', 'user'));
    }
    @IsTest static void selectIdControl() {
        System.assert(false, 'G2P|' + probe('SELECT Id FROM Account LIMIT 5', null));
    }
    @IsTest static void optionsDirect() {
        Account seed = new Account(Name = 'G2P direct seed');
        insert seed;
        String observed;
        try {
            Database.QueryOptions opts = Database.QueryOptions.builder().withExplicitNamespace(true).build();
            List<SObject> rows = Database.queryWithBinds('SELECT Id FROM Account LIMIT 1 SET OPTIONS :opts',
                new Map<String,Object>{'opts' => opts}, AccessLevel.SYSTEM_MODE);
            observed = 'rows|' + rows.size() + '|seed|' + (rows.size() == 1 && rows[0].Id == seed.Id);
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P|' + observed);
    }
}
