@IsTest private with sharing class DefaultAccess {
    static String save(List<SObject> rows) {
        List<String> replies = new List<String>();
        for (Database.SaveResult result : Database.insert(rows, false)) {
            if (result.isSuccess()) replies.add('OK');
            else {
                Database.Error err = result.getErrors()[0];
                replies.add(err.getStatusCode() + ':' + err.getFields());
            }
        }
        return String.join(replies, ';');
    }
    static SObject build(String kind, String label, Boolean load) {
        SObject row = Schema.getGlobalDescribe().get(kind).newSObject(null,load);
        row.put('Name', label);
        return row;
    }
    @IsTest static void mixed() {
        SObject changed = build('Group','Changed',true);
        changed.put('Type','Regular');
        SObject cloned = build('Group','Cloned',true).clone(false,true);
        System.assert(false,save(new List<SObject>{build('Group','Before',false),build('Group','Loaded',true),changed,cloned,build('Group','After',false)}));
    }
    @IsTest static void later() {
        List<SObject> rows = new List<SObject>{build('Group','Before',false),build('Group','Second',true),build('Group','Third',true)};
        try { Database.insert(rows,true); } catch (DmlException ex) {
            System.assert(false,ex.getDmlIndex(0)+'|'+ex.getDmlType(0)+'|'+ex.getDmlFieldNames(0));
        }
    }
    @IsTest static void defaults() {
        if (!Schema.getGlobalDescribe().containsKey('PayGroup')) { System.assert(false,'absent'); }
        SObject flag = build('PayGroup','Flag',true);
        Object f = flag.get('IsDefault');
        SObject frequency = build('PayGroup','Frequency',true);
        Object v = frequency.get('PayFrequency');
        SObject plain = build('PayGroup','Plain',true);
        SObject copy = plain.clone(false,true);
        SObject mapped = build('PayGroup','Map',true);
        Map<String,Object> m = mapped.getPopulatedFieldsAsMap();
        SObject explicit = build('PayGroup','Explicit',false);
        explicit.put('IsDefault',false);
        System.assert(false,save(new List<SObject>{flag,frequency,plain,copy,mapped,explicit}));
    }
    @IsTest static void setup() {
        Profile p = [SELECT Id FROM Profile WHERE Name='Standard User' LIMIT 1];
        User u = new User(ProfileId=p.Id,Alias='test',LastName='Test',Email='test@example.invalid',Username='test'+Crypto.getRandomInteger()+'@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT');
        insert u;
        System.runAs(u) {
            SObject loaded = build('PermissionSet','SourcePerm',true);
            loaded.put('Label','Source');
            SObject copy = loaded.clone(false,true);
            copy.put('Name','CopyPerm');
            SObject plain = build('PermissionSet','PlainPerm',false);
            plain.put('Label','Plain');
            System.assert(false,save(new List<SObject>{plain,loaded,copy}));
        }
    }
}
