@IsTest
private class RtwCatalogTest {
    static String failure(Exception error) {
        if (error instanceof DmlException) {
            DmlException dml = (DmlException) error;
            return dml.getDmlType(0) + '|' + String.join(dml.getDmlFieldNames(0), ',');
        }
        return error.getTypeName();
    }
    static String save(List<SObject> rows) {
        if (rows[0] == null) return 'absent';
        try { insert rows; return 'OK ' + rows.size(); } catch (Exception error) { return failure(error); }
    }
    static String savePartial(List<SObject> rows) {
        if (rows[0] == null) return 'absent';
        List<String> parts = new List<String>();
        for (Database.SaveResult result : Database.insert(rows, false)) {
            parts.add(result.isSuccess() ? 'OK' : result.getErrors()[0].getStatusCode() + '|' + String.join(result.getErrors()[0].getFields(), ','));
        }
        return String.join(parts, ',');
    }
    static Map<String, Object> itemFields() {
        Product2 product = new Product2(Name = 'Rtw');
        insert product;
        Schema.Location place = new Schema.Location(Name = 'Rtw', IsInventoryLocation = true);
        insert place;
        return new Map<String, Object>{'Product2Id' => product.Id, 'LocationId' => place.Id, 'QuantityOnHand' => 1};
    }
    static SObject build(String objectName, Map<String, Object> fields, Boolean loadDefaults) {
        Schema.SObjectType token = Schema.getGlobalDescribe().get(objectName);
        if (token == null) return null;
        SObject row = loadDefaults ? token.newSObject(null, true) : token.newSObject();
        for (String name : fields.keySet()) row.put(name, fields.get(name));
        return row;
    }
    static Object relay(String version, String action, Map<String, Object> args) {
        Type target = Type.forName('RtwCatalogRelay_' + version);
        if (target == null) return 'absent';
        return ((Callable) target.newInstance()).call(action, args);
    }
    static final List<String> TARGETS = new List<String>{'60', '66', '67', '68'};
    static final Map<String, Object> NONE = new Map<String, Object>();

    @IsTest static void itemThreeRows() {
        Map<String, Object> fields = itemFields();
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|IsProduct2Serialized', save(new List<SObject>{build('ProductItem', fields, true), build('ProductItem', fields, true), build('ProductItem', fields, true)}));
    }
    @IsTest static void itemMixedPartial() {
        Map<String, Object> fields = itemFields();
        System.assertEquals('OK,CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|IsProduct2Serialized,OK', savePartial(new List<SObject>{build('ProductItem', fields, false), build('ProductItem', fields, true), build('ProductItem', fields, false)}));
    }
    @IsTest static void itemRelaySave() {
        Map<String, Object> fields = itemFields();
        List<String> parts = new List<String>();
        for (String version : TARGETS) {
            parts.add(version + '=' + relay(version, 'save', new Map<String, Object>{'rows' => new List<SObject>{build('ProductItem', fields, true)}}));
        }
        System.assertEquals('60=OK 1;66=OK 1;67=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|IsProduct2Serialized;68=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|IsProduct2Serialized', String.join(parts, ';'));
    }
    @IsTest static void itemRelayLoad() {
        Map<String, Object> fields = itemFields();
        List<String> parts = new List<String>();
        for (String version : TARGETS) {
            Object row = relay(version, 'load', new Map<String, Object>{'type' => 'ProductItem', 'fields' => fields});
            parts.add(version + '=' + (row instanceof SObject ? save(new List<SObject>{(SObject) row}) : String.valueOf(row)));
        }
        System.assertEquals('60=OK 1;66=OK 1;67=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|IsProduct2Serialized;68=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|IsProduct2Serialized', String.join(parts, ';'));
    }
    @IsTest static void campaignThreeRows() {
        System.assertEquals('CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', save(new List<SObject>{build('ProductServiceCampaignItem', NONE, true), build('ProductServiceCampaignItem', NONE, true), build('ProductServiceCampaignItem', NONE, true)}));
    }
    @IsTest static void campaignRelaySave() {
        List<String> parts = new List<String>();
        for (String version : TARGETS) {
            SObject row = build('ProductServiceCampaignItem', NONE, true);
            parts.add(version + '=' + (row == null ? 'absent' : String.valueOf(relay(version, 'save', new Map<String, Object>{'rows' => new List<SObject>{row}}))));
        }
        System.assertEquals('60=FIELD_INTEGRITY_EXCEPTION|AssetId;66=FIELD_INTEGRITY_EXCEPTION|AssetId;67=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory;68=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', String.join(parts, ';'));
    }
    @IsTest static void campaignRelayLoad() {
        List<String> parts = new List<String>();
        for (String version : TARGETS) {
            Object row = relay(version, 'load', new Map<String, Object>{'type' => 'ProductServiceCampaignItem', 'fields' => NONE});
            parts.add(version + '=' + (row instanceof SObject ? save(new List<SObject>{(SObject) row}) : String.valueOf(row)));
        }
        System.assertEquals('60=FIELD_INTEGRITY_EXCEPTION|AssetId;66=FIELD_INTEGRITY_EXCEPTION|AssetId;67=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory;68=CANNOT_INSERT_UPDATE_ACTIVATE_ENTITY|StatusCategory', String.join(parts, ';'));
    }
}
