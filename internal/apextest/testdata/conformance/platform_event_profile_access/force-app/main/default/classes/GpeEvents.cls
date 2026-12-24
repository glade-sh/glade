@IsTest private class GpeEvents {
 static String b(Boolean v){ return v?'1':'0'; }
 static String err(Exception e){ return e.getTypeName()+' '+String.valueOf(e.getMessage()).replaceAll('(?<![A-Za-z0-9])(00|a0|001|003|005|00T|00U|002|0PS|00e)[A-Za-z0-9]{13,16}(?![A-Za-z0-9])','ID').left(250); }
 static User mk(String p){ User u=new User(Alias='gpe',Email='x@example.invalid',EmailEncodingKey='UTF-8',LastName='Cap',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='gpe-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); System.runAs(new User(Id=UserInfo.getUserId())){ insert u; } return u; }
 static void go(String p, Boolean ps){ User u=mk(p); if(ps){ System.runAs(new User(Id=UserInfo.getUserId())){ insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='GpeEv'].Id); } }
  List<String> r=new List<String>();
  for(ObjectPermissions x:[SELECT SobjectType,PermissionsRead,PermissionsCreate FROM ObjectPermissions WHERE Parent.Profile.Name=:p AND SobjectType IN ('EvNone__e','EvPs__e','EvPr__e') ORDER BY SobjectType]) r.add('profileRow.'+x.SobjectType+':'+b(x.PermissionsRead)+b(x.PermissionsCreate));
  System.runAs(u){ for(String o:new List<String>{'EvNone__e','EvPs__e','EvPr__e'}){
    Schema.SObjectType t=Schema.getGlobalDescribe().get(o); Schema.DescribeSObjectResult d=t.getDescribe(); Schema.DescribeFieldResult f=d.fields.getMap().get('Txt__c').getDescribe();
    r.add(o+'.object:'+b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable())+' field:'+b(f.isAccessible())+b(f.isCreateable())+b(f.isUpdateable()));
    for(AccessType a:new List<AccessType>{AccessType.CREATABLE,AccessType.READABLE}){ SObject s=t.newSObject(); s.put('Txt__c','x');
      try{ SObjectAccessDecision x=Security.stripInaccessible(a,new List<SObject>{s}); r.add(o+'.strip.'+a.name()+':ok kept='+b(x.getRecords()[0].isSet('Txt__c'))+' removed='+x.getRemovedFields().size()); }catch(Exception e){ r.add(o+'.strip.'+a.name()+':'+err(e)); } }
    SObject s=t.newSObject(); s.put('Txt__c','x');
    try{ Database.SaveResult sr=EventBus.publish(s); String m=''; for(Database.Error er:sr.getErrors()) m+=er.getStatusCode()+' '+er.getMessage(); r.add(o+'.publish:'+sr.isSuccess()+' '+m.left(200)); }catch(Exception e){ r.add(o+'.publish:'+err(e)); }
  } }
  System.assert(false,'PE|'+p+'|permset='+ps+'\n'+String.join(r,'\n')); }

 @IsTest static void cust() { go('GpeCustom',false); }
 @IsTest static void cust_ps() { go('GpeCustom',true); }
 @IsTest static void cm() { go('Contract Manager',false); }
 @IsTest static void cm_ps() { go('Contract Manager',true); }
 @IsTest static void mkt() { go('Marketing User',false); }
 @IsTest static void mkt_ps() { go('Marketing User',true); }
 @IsTest static void std() { go('Standard User',false); }
 @IsTest static void std_ps() { go('Standard User',true); }
}
