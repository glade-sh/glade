@IsTest private with sharing class DefaultWrites {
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
    @IsTest static void groups() {
        SObject changed = build('Group','Changed',true);
        changed.put('Type','Regular');
        SObject cloned = build('Group','Cloned',true).clone(false,true);
        SObject owner = build('Group','Owner',true);
        owner.put('OwnerId',UserInfo.getUserId());
        System.assert(false,save(new List<SObject>{build('Group','Before',false),build('Group','Loaded',true),changed,cloned,owner,build('Group','After',false)}));
    }
    @IsTest static void reads() {
        if (!Schema.getGlobalDescribe().containsKey('PayGroup')) { System.assert(false,'absent'); }
        SObject read = build('PayGroup','Read',true);
        Object flag = read.get('IsDefault');
        SObject written = build('PayGroup','Written',true);
        written.put('IsDefault',false);
        SObject mapped = build('PayGroup','Mapped',true);
        Map<String,Object> copy = mapped.getPopulatedFieldsAsMap();
        SObject cloned = read.clone(false,true);
        cloned.put('Name','Clone');
        System.assert(false,save(new List<SObject>{build('PayGroup','Untouched',true),read,written,mapped,cloned,build('PayGroup','Plain',false)}));
    }
    static SObject template(String label, String key) {
        SObject row = build('EmailTemplate',label,false);
        row.put('DeveloperName',key);
        row.put('FolderId',UserInfo.getUserId());
        row.put('TemplateType','text');
        return row;
    }
    @IsTest static void templates() {
        SObject bad = template('Missing','Fresh_Key');
        bad.put('FolderId',null);
        String first = save(new List<SObject>{bad,template('One','Fresh_Key'),template('Two','FRESH_KEY'),template('One','Other_Key'),template('Three','Fresh_Key')});
        System.assert(false,first+'|'+save(new List<SObject>{template('Again','Fresh_Key'),template('New','Third_Key')}));
    }
    @IsTest static void resources() {
        Id me = UserInfo.getUserId();
        String first = save(new List<SObject>{new ServiceResource(RelatedRecordId=me),new ServiceResource(Name='One',RelatedRecordId=me),new ServiceResource(Name='Two',RelatedRecordId=me)});
        System.assert(false,first+'|'+save(new List<SObject>{new ServiceResource(Name='Other',RelatedRecordId=me)}));
    }
    @IsTest static void workloads() {
        Datetime start = Datetime.now().addDays(-3);
        System.assert(false,save(new List<SObject>{new Workload(Name='Dates'),new Workload(StartDateTime=start,EndDateTime=start.addDays(1)),new Workload(Name='End',StartDateTime=start,EndDateTime=null),new Workload(Name='Start',EndDateTime=start),new Workload(Name='Complete',StartDateTime=start,EndDateTime=start.addDays(1))}));
    }
}
