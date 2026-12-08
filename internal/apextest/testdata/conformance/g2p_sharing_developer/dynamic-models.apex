List<EntityDefinition> entities = Database.query('SELECT QualifiedApiName,InternalSharingModel,ExternalSharingModel FROM EntityDefinition WHERE QualifiedApiName IN (\'Case\',\'Lead\') ORDER BY QualifiedApiName');
List<String> observed = new List<String>();
for (EntityDefinition e : entities) {
  observed.add(e.QualifiedApiName+'|'+e.InternalSharingModel+'|'+e.ExternalSharingModel);
}
System.assert(false,'G2P005MODELS='+JSON.serialize(observed));
