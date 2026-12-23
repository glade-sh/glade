@IsTest
private class N1Strip {
 static String probe(String kind) {
  String o = kind + ':';
  SObjectType t = Schema.getGlobalDescribe().get(kind);
  if (t == null) return o + 'absent;';
  Schema.DescribeSObjectResult d = t.getDescribe();
  o += (d.isAccessible() ? 'R' : '-') + (d.isCreateable() ? 'C' : '-') + (d.isUpdateable() ? 'U' : '-') + (d.isDeletable() ? 'D' : '-') + (d.isQueryable() ? 'Q' : '-');
  for (AccessType a : new List<AccessType>{AccessType.READABLE, AccessType.CREATABLE, AccessType.UPDATABLE, AccessType.UPSERTABLE}) {
   try { Security.stripInaccessible(a, new List<SObject>{t.newSObject()}); o += ',ok'; }
   catch (Exception e) { String m = e.getMessage(); o += ',' + (m == 'No access to entity' ? 'bare' : m == 'No access to entity: ' + d.getName() ? 'named' : e.getTypeName() + '|' + m); }
  }
  return o + ';';
 }
 @IsTest static void probe() {
  List<String> kinds = new List<String>{'BusinessHours', 'Holiday', 'Account', 'Contact', 'Case', 'Lead', 'Task', 'Event', 'User', 'Profile', 'PermissionSet', 'Organization', 'RecordType', 'Group', 'QueueSobject', 'EmailTemplate', 'Folder', 'Document', 'Report', 'Dashboard', 'ContentDocument', 'ContentVersion', 'ContentWorkspace', 'CaseStatus', 'TaskStatus', 'OpportunityStage', 'Product2', 'Pricebook2', 'Campaign', 'ApexClass', 'StaticResource', 'CronTrigger', 'AsyncApexJob', 'ProcessInstance', 'Topic', 'FeedItem', 'CollaborationGroup', 'Attachment', 'Note', 'Asset', 'Contract', 'Order', 'Period', 'UserRole', 'OrgWideEmailAddress', 'Network', 'Solution', 'Idea', 'AuthSession', 'LoginHistory'};
  Id prof = [SELECT Id FROM Profile WHERE Name = 'Minimum Access - Salesforce' LIMIT 1].Id;
  User actor = new User(Username = 'n1strip' + Crypto.getRandomLong() + '@example.invalid', Alias = 'n1strip', Email = 'n1@example.invalid', LastName = 'N1', ProfileId = prof, TimeZoneSidKey = 'America/Los_Angeles', LocaleSidKey = 'en_US', EmailEncodingKey = 'UTF-8', LanguageLocaleKey = 'en_US');
  String o = '';
  for (String k : kinds) o += probe(k);
  String p = '';
  System.runAs(actor) { for (String k : kinds) p += probe(k); }
  System.assert(false, 'ADMIN ' + o + ' MIN ' + p);
 }
}
