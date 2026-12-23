String o = '';
for (String t : new List<String>{'Sfb__Feed', 'Sfb__c'}) {
  o += '\n' + t + ' feedEnabled=' + Schema.getGlobalDescribe().get(t).getDescribe().isFeedEnabled() + ':';
  List<String> l = new List<String>();
  for (Schema.ChildRelationship c : Schema.getGlobalDescribe().get(t).getDescribe().getChildRelationships())
    l.add(String.valueOf(c.getChildSObject()) + '.' + String.valueOf(c.getField()) + '=' + c.getRelationshipName() + (c.isCascadeDelete()?'+casc':'') + (c.isRestrictedDelete()?'+restr':''));
  l.sort(); o += String.join(l, ';');
}
System.assert(false, 'OUT:' + o);
