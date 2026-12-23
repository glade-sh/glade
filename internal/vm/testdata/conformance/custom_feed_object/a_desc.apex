Schema.DescribeSObjectResult d = Schema.getGlobalDescribe().get('Sfb__Feed').getDescribe();
String o = d.getName() + '|' + d.getLabel() + '|' + d.getLabelPlural() + '|' + d.getLocalName() + '|pre=' + d.getKeyPrefix()
 + '|acc=' + d.isAccessible() + ',c=' + d.isCreateable() + ',u=' + d.isUpdateable() + ',d=' + d.isDeletable() + ',und=' + d.isUndeletable()
 + ',q=' + d.isQueryable() + ',s=' + d.isSearchable() + ',m=' + d.isMergeable() + ',cu=' + d.isCustom() + ',feed=' + d.isFeedEnabled() + ',dep=' + d.isDeprecatedAndHidden();
Map<String, Schema.SObjectField> m = d.fields.getMap();
List<String> names = new List<String>(m.keySet()); names.sort();
for (String n : names) {
  Schema.DescribeFieldResult f = m.get(n).getDescribe();
  String flags = (f.isCreateable()?'C':'-') + (f.isUpdateable()?'U':'-') + (f.isNillable()?'N':'-') + (f.isFilterable()?'F':'-') + (f.isSortable()?'S':'-') + (f.isGroupable()?'G':'-') + (f.isDefaultedOnCreate()?'D':'-') + (f.isAccessible()?'A':'-') + (f.isNameField()?'M':'-') + (f.isIdLookup()?'I':'-');
  List<String> refs = new List<String>(); for (Schema.SObjectType t : f.getReferenceTo()) refs.add(String.valueOf(t));
  o += '\n' + f.getName() + ':' + f.getType() + ':' + flags + ':' + f.getLength() + ':' + f.getRelationshipName() + ':' + String.join(refs, ',') + ':' + f.getLabel();
}
System.assert(false, 'OUT:' + o);
