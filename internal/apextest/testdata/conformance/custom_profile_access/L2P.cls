@IsTest public class L2P {
 static Integer n=0;
 public static String b(Boolean v){ return v?'1':'0'; }
 public static User actor(String p){ n++; User u=new User(Alias='l2p'+n,Email='l2p@example.invalid',EmailEncodingKey='UTF-8',LastName='L2',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='l2p-'+n+'-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); insert u; return u; }
 public static String o(Schema.DescribeSObjectResult d){ return b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable())+b(d.isQueryable())+b(d.isUndeletable()); }
 public static String f(Schema.DescribeFieldResult d){ return b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable()); }
 public static String all(Schema.SObjectType t){ List<String> r=new List<String>(); Map<String,Schema.SObjectField> m=t.getDescribe().fields.getMap(); List<String> k=new List<String>(m.keySet()); k.sort(); for(String s:k) r.add(s+'='+f(m.get(s).getDescribe())); return t+' '+o(t.getDescribe())+' '+String.join(r,','); }
 public static List<Schema.SObjectType> TYPES=new List<Schema.SObjectType>{PermAlpha__c.SObjectType,PermBeta__c.SObjectType,PermSet__c.SObjectType,PermEvt__e.SObjectType,PermMd__mdt.SObjectType,Account.SObjectType,Opportunity.SObjectType};
 public static void grant(User u,String p){ insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:p].Id); }
 public static String op(String label,Integer k){
  try {
   if(k==0) return label+':'+Database.query('SELECT Id,Txt__c FROM PermAlpha__c WITH USER_MODE').size();
   if(k==1) return label+':'+Database.query('SELECT Id,Flag__c FROM PermAlpha__c').size();
   if(k==2) { insert new PermAlpha__c(Name='x',Req__c='r'); return label+':ok'; }
   if(k==3) { insert new PermAlpha__c(Name='x',Req__c='r',Flag__c=true); return label+':ok'; }
   if(k==4) { Database.insert(new PermAlpha__c(Name='x',Req__c='r',Flag__c=true),AccessLevel.USER_MODE); return label+':ok'; }
   if(k==5) { Database.insert(new PermAlpha__c(Name='x',Req__c='r',Flag__c=true),AccessLevel.SYSTEM_MODE); return label+':ok'; }
   if(k==6) { SObjectAccessDecision d=Security.stripInaccessible(AccessType.CREATABLE,new List<PermAlpha__c>{new PermAlpha__c(Name='x',Req__c='r',Flag__c=true,Txt__c='t')}); return label+':'+d.getRemovedFields(); }
   if(k==7) return label+':'+Database.query('SELECT Id,Flag__c FROM PermAlpha__c WITH SECURITY_ENFORCED').size();
   if(k==8) { SObjectAccessDecision d=Security.stripInaccessible(AccessType.READABLE,new List<PermAlpha__c>{new PermAlpha__c(Name='x',Req__c='r',Flag__c=true,Txt__c='t')}); return label+':'+d.getRemovedFields(); }
  } catch(Exception e){ return label+':'+e.getTypeName()+' '+e.getMessage(); }
  return label+':none';
 }
}
