public class WorkEntryProbe implements Queueable {
    private String kind;
    private Id subject;
    private Id original;
    public WorkEntryProbe(String kind, Id subject, Id original) {
        this.kind = kind;
        this.subject = subject;
        this.original = original;
    }

    public void execute(QueueableContext context) {
        String result = observe('queue', kind, subject, original);
        insert new Account(Name='Work Entry Audit', Description=result);
    }

    public static String observe(String route, String kind, Id subject, Id original) {
        Map<String,Schema.RecordTypeInfo> infos = WorkEntry__c.SObjectType.getDescribe().getRecordTypeInfosByDeveloperName();
        Schema.RecordTypeInfo open = infos.get('SampleOpen');
        Schema.RecordTypeInfo restricted = infos.get('SampleRestricted');
        Id caller = UserInfo.getUserId();
        String role = caller == subject ? 'subject' : (caller == original ? 'original' : 'other');
        Id rt = kind == 'omitted' ? null : infos.get(kind).getRecordTypeId();
        WorkEntry__c child;
        if (kind == 'omitted') {
            child = new WorkEntry__c(Name='probe');
        } else {
            child = new WorkEntry__c(Name='probe',RecordTypeId=rt);
        }
        Database.SaveResult sr = Database.insert(child,false);
        List<String> errors = new List<String>();
        for (Database.Error err : sr.getErrors()) {
            List<String> fields = err.getFields();
            errors.add(String.valueOf(err.getStatusCode()) + '[' + String.join(fields, ',') + ']');
        }
        String stored = 'none';
        if (sr.isSuccess()) {
            Id rowId = sr.getId();
            WorkEntry__c saved = [SELECT RecordTypeId FROM WorkEntry__c WHERE Id=:rowId];
            stored = saved.RecordTypeId == open.getRecordTypeId() ? 'SampleOpen' :
                (saved.RecordTypeId == restricted.getRecordTypeId() ? 'SampleRestricted' :
                (saved.RecordTypeId == null ? 'null' : 'other'));
        }
        return String.join(new List<String>{
            route, kind, role, String.valueOf(open.isActive()), String.valueOf(restricted.isActive()),
            String.valueOf(open.isAvailable()), String.valueOf(restricted.isAvailable()),
            String.valueOf(open.isDefaultRecordTypeMapping()), String.valueOf(restricted.isDefaultRecordTypeMapping()),
            String.valueOf(sr.isSuccess()), String.valueOf(errors.size()), String.join(errors, ','), stored
        }, '|');
    }
}
