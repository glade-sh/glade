public class ProbeVersionCutoff {
    public static String measure() {
        ContentVersion first = new ContentVersion(
            Title='One', PathOnClient='template.txt', VersionData=Blob.valueOf('one'));
        insert first;
        Id firstId = first.Id;
        Id documentId = [SELECT ContentDocumentId FROM ContentVersion WHERE Id=:firstId].ContentDocumentId;
        ContentVersion second = new ContentVersion(
            Title='Two', PathOnClient='template.txt', VersionData=Blob.valueOf('two'), ContentDocumentId=documentId);
        insert second;
        List<ProbeVersion__c> rows = new List<ProbeVersion__c>{
            new ProbeVersion__c(Name='One', Active__c=true, Sequence__c=1, PayloadId__c=first.Id,
                EffectiveAt__c=Datetime.newInstanceGmt(2024,2,1,0,0,0)),
            new ProbeVersion__c(Name='Two', Active__c=true, PayloadId__c=second.Id,
                EffectiveAt__c=Datetime.newInstanceGmt(2024,2,1,0,0,0))
        };
        insert rows;
        Set<Id> ids = new Map<Id, ProbeVersion__c>(rows).keySet();
        List<String> out = new List<String>();
        for (String nullClause : new List<String>{'', ' NULLS FIRST', ' NULLS LAST'}) {
            ProbeVersion__c choice = Database.query(
                'SELECT PayloadId__c FROM ProbeVersion__c WHERE Active__c = true AND Id IN :ids ' +
                'ORDER BY EffectiveAt__c DESC, Sequence__c DESC' + nullClause + ' LIMIT 1');
            Id versionId = Id.valueOf(choice.PayloadId__c);
            ContentVersion version = [SELECT VersionData, IsLatest FROM ContentVersion WHERE Id=:versionId];
            out.add(version.VersionData.toString() + '/' + String.valueOf(version.IsLatest));
        }
        for (String boundary : new List<String>{'2024-02-01', '2024-02-01T00:00:00Z', '2024-02-01T00:00:00.500Z'}) {
            try {
                List<ProbeVersion__c> versions = Database.query(
                    'SELECT Id FROM ProbeVersion__c WHERE Active__c = true AND Id IN :ids AND EffectiveAt__c < ' +
                    boundary + ' ORDER BY EffectiveAt__c DESC, Sequence__c DESC LIMIT 1');
                out.add(String.valueOf(versions.size()));
            } catch (QueryException problem) {
                out.add(problem.getMessage().contains('must be of type') ? 'dateTypeError' : 'otherQueryError');
            }
        }
        return String.join(out, ',');
    }
}
