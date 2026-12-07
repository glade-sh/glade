Savepoint fgDmlCaptureSavepoint = Database.setSavepoint();
// Run in a disposable Developer scratch org. Record outcomes, do not assume success.
Map<String,Object> results = new Map<String,Object>();
List<String> titles = new List<String>{'DML Icon Space','DML-Icon+Punctuation','DML Icon Space'};
List<Id> documents = new List<Id>();
for (Integer i = 0; i < titles.size(); i++) {
    try {
        ContentVersion v = new ContentVersion(Title=titles[i], PathOnClient='icon.txt', VersionData=Blob.valueOf('dml probe'), IsAssetEnabled=true);
        insert v;
        ContentVersion stored = [SELECT ContentDocumentId FROM ContentVersion WHERE Id = :v.Id];
        documents.add(stored.ContentDocumentId);
        results.put('insert.'+i, 'inserted');
    } catch (Exception ex) { results.put('insert.'+i, ex.getTypeName()+':'+ex.getMessage()); }
}
if (!documents.isEmpty()) {
    try {
        ContentVersion later = new ContentVersion(ContentDocumentId=documents[0], Title='DML Icon Later', PathOnClient='icon.txt', VersionData=Blob.valueOf('later'), IsAssetEnabled=true);
        insert later;
        results.put('later', 'inserted');
    } catch (Exception ex) { results.put('later', ex.getTypeName()+':'+ex.getMessage()); }
}
List<Object> assets = new List<Object>();
for (ContentAsset asset : [SELECT ContentDocumentId, DeveloperName FROM ContentAsset WHERE ContentDocumentId IN :documents ORDER BY DeveloperName]) {
    Integer position = documents.indexOf(asset.ContentDocumentId);
    assets.add(new Map<String,Object>{'documentIndex'=>position, 'developerName'=>asset.DeveloperName});
}
results.put('assets', assets);
results.put('unfilteredCount', [SELECT count() FROM ContentAsset]);
System.debug('OBSERVED|' + EncodingUtil.base64Encode(Blob.valueOf(JSON.serialize(results))));

Database.rollback(fgDmlCaptureSavepoint);
