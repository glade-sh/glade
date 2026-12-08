@IsTest private class GpCase {
 @IsTest static void t() {
  Map<String, Object> o = new Map<String, Object>();
  for (String f : new List<String>{'Cg_Grp__c', 'Cg_None__c'}) {
   try { Case c = new Case(Subject = 's'); c.put(f, 'v'); insert c; o.put(f, 'inserted'); } catch (Exception e) { o.put(f, e.getTypeName() + '|' + e.getMessage()); }
  }
  System.assert(false, 'OBS|' + JSON.serialize(o));
 } }