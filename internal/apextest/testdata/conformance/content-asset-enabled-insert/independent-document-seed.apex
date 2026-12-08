Savepoint sp = Database.setSavepoint();
Map<String,Object> result = new Map<String,Object>();
try {
 ContentVersion version = new ContentVersion(Title='Independent DML Document', PathOnClient='seed.txt', VersionData=Blob.valueOf('seed'));
 insert version;
 version = [SELECT ContentDocumentId FROM ContentVersion WHERE Id=:version.Id];
 ContentAsset asset = new ContentAsset(DeveloperName='IndependentDmlProbe', MasterLabel='Independent DML Probe', ContentDocumentId=version.ContentDocumentId);
 insert asset;
 result.put('insert','inserted');
 result.put('filteredCount',[SELECT count() FROM ContentAsset WHERE ContentDocumentId=:version.ContentDocumentId]);
 result.put('unfilteredCount',[SELECT count() FROM ContentAsset]);
} catch (Exception e) { result.put('insert',e.getTypeName()+':'+e.getMessage()); }
System.debug('OBSERVED|' + EncodingUtil.base64Encode(Blob.valueOf(JSON.serialize(result))));
Database.rollback(sp);
