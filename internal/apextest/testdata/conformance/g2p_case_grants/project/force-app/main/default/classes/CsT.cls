@IsTest private class CsT { @IsTest static void t() {
Map<String,Object> o = new Map<String,Object>();
Map<String, Schema.SObjectField> fm = Schema.SObjectType.Case.fields.getMap();
for (String f : new List<String>{'Cap_None__c', 'Cap_RO__c', 'Cap_RW__c', 'Cap_Mut__c'}) {
  Boolean inMap = fm.containsKey(f.toLowerCase());
  List<Object> r = new List<Object>{inMap};
  if (inMap) { Schema.DescribeFieldResult d = fm.get(f.toLowerCase()).getDescribe(); r.add(d.isAccessible() + '/' + d.isCreateable() + '/' + d.isUpdateable()); }
  CapState.ran = 0;
  try { Case c = new Case(Subject = 's'); c.put(f, 'v'); insert c; r.add('inserted'); } catch (Exception e) { r.add(e.getTypeName() + '|' + e.getMessage()); }
  r.add('trigger:' + CapState.ran);
  CapState.ran = 0;
  try { Case c = new Case(Subject = 's'); c.put(f, 'v'); Database.SaveResult s = Database.insert(c, false); r.add(s.isSuccess() + '/' + s.getErrors().size() + (s.getErrors().isEmpty() ? '' : '/' + String.valueOf(s.getErrors()[0].getStatusCode()))); } catch (Exception e) { r.add(e.getTypeName() + '|' + e.getMessage()); }
  r.add('trigger:' + CapState.ran);
  o.put(f, r);
}
System.assert(false, 'OBS|' + JSON.serialize(o));
} }
