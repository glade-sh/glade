@IsTest private class R2AccMin {
 static String esc(Exception p){ return p.getTypeName()+'|'+p.getMessage(); }
 static void run(String kind) {
  Id prof=[SELECT Id FROM Profile WHERE Name='Minimum Access - Salesforce' LIMIT 1].Id;
  User actor=new User(Username='r2facet'+Crypto.getRandomLong()+'@example.invalid',Alias='r2facet',Email='r2@example.invalid',LastName='R2',ProfileId=prof,TimeZoneSidKey='America/Los_Angeles',LocaleSidKey='en_US',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US');
  Map<String,Object> o=new Map<String,Object>();
  System.runAs(new User(Id=UserInfo.getUserId())) { insert actor; }
  Schema.SObjectType typ=Schema.getGlobalDescribe().get(kind);
  if(typ==null) { System.assert(false,'R2|absent'); }
  Set<String> settable=new Set<String>{'BusinessHours','Account','Lead','Holiday','ContentDocument','R2Plain__c'};
  System.runAs(actor) {
   Schema.DescribeSObjectResult d=typ.getDescribe();
   o.put('d',new List<Boolean>{d.isAccessible(),d.isCreateable(),d.isUpdateable(),d.isDeletable(),d.isQueryable()});
   Schema.SObjectField f=d.fields.getMap().get(kind=='ContentDocument'||kind=='ContentVersion'?'Title':(kind=='Task'||kind=='Event'?'Subject':(kind=='Lead'?'LastName':'Name')));
   Schema.DescribeFieldResult g=f.getDescribe(); o.put('f',new List<Boolean>{g.isAccessible(),g.isCreateable(),g.isUpdateable()});
   SObject row=typ.newSObject();
   try { row.put(f,'R2'); } catch(Exception p) { o.put('put',esc(p)); }
   for(AccessType a:new List<AccessType>{AccessType.READABLE,AccessType.CREATABLE,AccessType.UPDATABLE,AccessType.UPSERTABLE}) {
    try { SObjectAccessDecision x=Security.stripInaccessible(a,new List<SObject>{row}); o.put(a.name(),x.getRemovedFields()); } catch(Exception p) { o.put(a.name(),esc(p)); }
   }
   try { o.put('q',Database.query('SELECT Id FROM '+kind+' LIMIT 1',AccessLevel.USER_MODE).size()); } catch(Exception p) { o.put('q',esc(p)); }
   try { Database.SaveResult s=Database.insert(row,false,AccessLevel.USER_MODE); o.put('iu',s.isSuccess()?'ok':s.getErrors()[0].getStatusCode()+'|'+s.getErrors()[0].getMessage()); } catch(Exception p) { o.put('iu',esc(p)); }
  }
  System.assert(false,'R2|'+JSON.serialize(o));
 }
 @IsTest static void kBusinessHours() { run('BusinessHours'); }
 @IsTest static void kContentDocument() { run('ContentDocument'); }
 @IsTest static void kAccount() { run('Account'); }
 @IsTest static void kLead() { run('Lead'); }
 @IsTest static void kHoliday() { run('Holiday'); }
 @IsTest static void kOrganization() { run('Organization'); }
 @IsTest static void kProfile() { run('Profile'); }
 @IsTest static void kEvent() { run('Event'); }
 @IsTest static void kTask() { run('Task'); }
 @IsTest static void kContentVersion() { run('ContentVersion'); }
 @IsTest static void kR2Plain() { run('R2Plain__c'); }
}
