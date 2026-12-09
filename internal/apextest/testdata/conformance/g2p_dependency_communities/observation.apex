List<String> models = new List<String>();
for (EntityDefinition entity : [SELECT QualifiedApiName, InternalSharingModel, ExternalSharingModel
                               FROM EntityDefinition WHERE QualifiedApiName IN ('Case', 'Lead')]) {
    models.add(entity.QualifiedApiName + '=' + entity.InternalSharingModel + '/' + entity.ExternalSharingModel);
}
models.sort();
List<EntityDefinition> missing = [SELECT QualifiedApiName FROM EntityDefinition WHERE QualifiedApiName = 'AbsentSharingProbe__c'];
System.assert(false, 'MODELS|' + String.join(models, ',') + '|missing=' + missing.size());
