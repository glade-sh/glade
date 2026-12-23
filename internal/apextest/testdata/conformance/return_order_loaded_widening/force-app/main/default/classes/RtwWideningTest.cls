@IsTest
private class RtwWideningTest {
    static String failure(Exception error) {
        if (error instanceof DmlException) {
            DmlException dml = (DmlException) error;
            return dml.getDmlType(0) + '|' + String.join(dml.getDmlFieldNames(0), ',');
        }
        return error.getTypeName();
    }
    static String save(List<SObject> rows) {
        try { insert rows; return 'OK ' + rows.size(); } catch (Exception error) { return failure(error); }
    }
    static String savePartial(List<SObject> rows) {
        List<String> parts = new List<String>();
        for (Database.SaveResult result : Database.insert(rows, false)) {
            parts.add(result.isSuccess() ? 'OK' : result.getErrors()[0].getStatusCode() + '|' + String.join(result.getErrors()[0].getFields(), ','));
        }
        return String.join(parts, ',');
    }
    static String saveUserMode(SObject row) {
        try { Database.insert(row, AccessLevel.USER_MODE); return 'OK'; } catch (Exception error) { return failure(error); }
    }
    static Id account() { Account a = new Account(Name = 'Rtw'); insert a; return a.Id; }
    static SObject loaded(Id accountId) {
        SObject row = Schema.getGlobalDescribe().get('ReturnOrder').newSObject(null, true);
        row.put('AccountId', accountId);
        return row;
    }
    static String category(SObject row) { return String.valueOf(row.getPopulatedFieldsAsMap().get('StatusCategory')); }
    static Object relay(String version, String action, Map<String, Object> args) {
        Type target = Type.forName('RtwRelay_' + version);
        if (target == null) return 'absent';
        return ((Callable) target.newInstance()).call(action, args);
    }
    static final List<String> TARGETS = new List<String>{'60', '66', '67', '68'};

    @IsTest static void relaySave() {
        Id accountId = account();
        List<String> parts = new List<String>();
        for (String version : TARGETS) {
            parts.add(version + '=' + relay(version, 'save', new Map<String, Object>{'rows' => new List<SObject>{loaded(accountId)}}));
        }
        System.assertEquals('60=OK 1;66=OK 1;67=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory;68=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', String.join(parts, ';'));
    }
    @IsTest static void relayLoad() {
        Id accountId = account();
        List<String> parts = new List<String>();
        for (String version : TARGETS) {
            Object row = relay(version, 'load', new Map<String, Object>{'accountId' => accountId});
            if (row instanceof SObject) {
                parts.add(version + '=' + category((SObject) row) + ' ' + save(new List<SObject>{(SObject) row}));
            } else {
                parts.add(version + '=' + row);
            }
        }
        System.assertEquals('60=Activated CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory;66=Activated CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory;67=Activated CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory;68=Activated CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', String.join(parts, ';'));
    }
    @IsTest static void runAsUserMode() {
        SObject row = loaded(account());
        String obs;
        System.runAs(new User(Id = UserInfo.getUserId())) { obs = saveUserMode(row); }
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', obs);
    }
    @IsTest static void runAsLoaded() {
        Id accountId = account();
        String obs;
        System.runAs(new User(Id = UserInfo.getUserId())) {
            SObject row = loaded(accountId);
            obs = category(row) + ' ' + save(new List<SObject>{row});
        }
        System.assertEquals('Activated CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', obs);
    }
    @IsTest static void threeRows() {
        Id accountId = account();
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', save(new List<SObject>{loaded(accountId), loaded(accountId), loaded(accountId)}));
    }
    @IsTest static void mixedLoadedFirst() {
        Id accountId = account();
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', save(new List<SObject>{loaded(accountId), new ReturnOrder(AccountId = accountId)}));
    }
    @IsTest static void mixedPlainFirst() {
        Id accountId = account();
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', save(new List<SObject>{new ReturnOrder(AccountId = accountId), loaded(accountId)}));
    }
    @IsTest static void mixedPartial() {
        Id accountId = account();
        System.assertEquals('OK,CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory,OK', savePartial(new List<SObject>{new ReturnOrder(AccountId = accountId), loaded(accountId), new ReturnOrder(AccountId = accountId)}));
    }
}
