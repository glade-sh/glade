@IsTest private class G2FieldsMode__API__ {
    @IsTest static void SYSTEM_MODEFields() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account LIMIT 5', AccessLevel.SYSTEM_MODE);
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void SYSTEM_MODEControl() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT Id FROM Account LIMIT 5', AccessLevel.SYSTEM_MODE);
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void SYSTEM_MODEInvalid() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT G2pAbsent__c FROM Account LIMIT 5', AccessLevel.SYSTEM_MODE);
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void USER_MODEFields() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT FIELDS(STANDARD) FROM Account LIMIT 5', AccessLevel.USER_MODE);
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void USER_MODEControl() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT Id FROM Account LIMIT 5', AccessLevel.USER_MODE);
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
    @IsTest static void USER_MODEInvalid() {
        String observed;
        try {
            List<SObject> rows = Database.query('SELECT G2pAbsent__c FROM Account LIMIT 5', AccessLevel.USER_MODE);
            observed = 'ROWS|' + rows.size();
        } catch (Exception e) {
            observed = e.getTypeName() + '|' + e.getMessage();
        }
        System.assert(false, 'G2P21|' + observed);
    }
}
