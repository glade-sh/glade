@IsTest private with sharing class InsertNeighbors {
    static SObject loaded(String kind) {
        SObject row = Schema.getGlobalDescribe().get(kind).newSObject(null,true);
        row.put('Name','Loaded');
        return row;
    }
    static String save(List<SObject> rows) {
        Integer d = Limits.getDmlStatements();
        Integer n = Limits.getDmlRows();
        List<String> answers = new List<String>();
        try {
            for (Database.SaveResult result : Database.insert(rows,false)) {
                if (result.isSuccess()) answers.add('OK');
                else {
                    Database.Error e = result.getErrors()[0];
                    answers.add(e.getStatusCode()+':'+e.getFields());
                }
            }
        } catch (Exception e) {
            answers.add(e.getTypeName()+':'+e.getMessage());
        }
        String ids = '';
        for (SObject row : rows) ids += row.Id == null ? '0' : '1';
        return String.join(answers,';')+'|'+ids+'|'+(Limits.getDmlStatements()-d)+'/'+(Limits.getDmlRows()-n);
    }
    @IsTest static void repeated() {
        SObject g = loaded('Group');
        System.assert(false,save(new List<SObject>{g,new Group(Name='OK'),g}));
    }
    @IsTest static void onlyRepeated() {
        SObject g = loaded('Group');
        System.assert(false,save(new List<SObject>{g,g}));
    }
    @IsTest static void repeatedSetup() {
        SObject a = Schema.getGlobalDescribe().get('AuthProvider').newSObject();
        System.assert(false,save(new List<SObject>{a,new Group(Name='OK'),a}));
    }
    @IsTest static void singleSetup() {
        SObject a = Schema.getGlobalDescribe().get('AuthProvider').newSObject();
        System.assert(false,save(new List<SObject>{loaded('Group'),a}));
    }
    @IsTest static void mixedSetup() {
        SObject a = Schema.getGlobalDescribe().get('AuthProvider').newSObject();
        SObject b = Schema.getGlobalDescribe().get('BusinessHours').newSObject();
        System.assert(false,save(new List<SObject>{a,loaded('Group'),new Group(Name='OK'),b}));
    }
    static Account master() {
        return new Account(Name='Master',RecordTypeId='012000000000000AAA');
    }
    @IsTest static void accounts() {
        System.assert(false,save(new List<SObject>{master(),new Account(Name='OK')}));
    }
    @IsTest static void accountAfter() {
        if (!Schema.getGlobalDescribe().containsKey('PayGroup')) System.assert(false,'absent');
        SObject pay = loaded('PayGroup');
        Map<String,Object> copy = pay.getPopulatedFieldsAsMap();
        System.assert(false,save(new List<SObject>{pay,master()}));
    }
    @IsTest static void accountBefore() {
        if (!Schema.getGlobalDescribe().containsKey('PayGroup')) System.assert(false,'absent');
        SObject pay = loaded('PayGroup');
        Map<String,Object> copy = pay.getPopulatedFieldsAsMap();
        System.assert(false,save(new List<SObject>{master(),pay,new Account(Name='OK')}));
    }
    @IsTest static void resources() {
        String full = UserInfo.getUserId();
        String shortId = full.substring(0,15);
        String first = save(new List<SObject>{new ServiceResource(Name='One',RelatedRecordId=full),new ServiceResource(Name='Two',RelatedRecordId=shortId)});
        System.assert(false,first+' / '+save(new List<SObject>{new ServiceResource(Name='Later',RelatedRecordId=shortId)}));
    }
    @IsTest static void reverseResources() {
        String full = UserInfo.getUserId();
        String shortId = full.substring(0,15);
        System.assert(false,save(new List<SObject>{new ServiceResource(RelatedRecordId=full),new ServiceResource(Name='One',RelatedRecordId=shortId),new ServiceResource(Name='Two',RelatedRecordId=full)}));
    }
}
