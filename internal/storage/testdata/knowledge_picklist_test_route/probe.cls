@IsTest private class DescribeKnowledgeProbe68 {
 @IsTest static void verifyLabels() {
  Integer seen=0;
  for (Schema.PicklistEntry e : Schema.SObjectType.ListView.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) {
   if (e.getValue() == 'Knowledge__ka' || e.getValue() == 'Knowledge__kav') { System.assertEquals(null, e.getLabel()); seen++; }
  }
  for (Schema.PicklistEntry e : Schema.SObjectType.RecordType.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) {
   if (e.getValue() == 'Knowledge__kav') { System.assertEquals(null, e.getLabel()); seen++; }
  }
  for (Schema.PicklistEntry e : Schema.SObjectType.ObjectPermissions.fields.getMap().get('SobjectType').getDescribe().getPicklistValues()) {
   if (e.getValue() == 'Knowledge__kav') { System.assertEquals('Knowledge', e.getLabel()); seen++; }
  }
  System.assertEquals(4, seen);
 }
}
