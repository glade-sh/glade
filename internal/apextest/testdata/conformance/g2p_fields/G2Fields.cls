@IsTest private class G2Fields__API__ {
    @IsTest static void contact() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD) FROM Contact LIMIT 5');
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void otherLimit() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account LIMIT 1');
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void noLimit() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account');
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void projection() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD), Parent.Name FROM Account LIMIT 5');
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void filter() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account WHERE Id != null LIMIT 5');
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void semiJoin() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account WHERE Id IN (SELECT AccountId FROM Contact) LIMIT 5');
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void invalidProjection() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD), G2pAbsent__c FROM Account LIMIT 5');
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void acceptControl() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT Id FROM Account LIMIT 5');
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void rejectControl() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT G2pAbsent__c FROM Account LIMIT 5');
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
}
