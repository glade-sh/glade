@IsTest private class AssetMasterLabelProbe { @IsTest static void probe() {
Savepoint sp = Database.setSavepoint();
List<String> titles = new List<String>{'Sample Icon', 'Sample-Icon+Print', 'Sample Icon'};
List<String> observations = new List<String>();
for (String title : titles) {
    ContentVersion version = new ContentVersion(Title=title, PathOnClient='icon.txt', VersionData=Blob.valueOf('test'), IsAssetEnabled=true);
    insert version;
    Id documentId = [SELECT ContentDocumentId FROM ContentVersion WHERE Id = :version.Id].ContentDocumentId;
    ContentAsset asset = [SELECT DeveloperName, MasterLabel FROM ContentAsset WHERE ContentDocumentId = :documentId];
    observations.add(asset.DeveloperName + '=' + asset.MasterLabel);
}
Database.rollback(sp);
System.assert(false, 'ASSET_LABEL_OBS|' + String.join(observations, ',') );
} }
