@IsTest private class T7Cpu {
 static Id pid; static Id aid;
 static void seed(){ T7Parent__c p=new T7Parent__c(Name='p'); insert p; pid=p.Id; Account a=new Account(Name='a'); insert a; aid=a.Id; insert new Contact(LastName='c',AccountId=aid); insert new T7Alpha__c(Name='x',Parent__c=pid,Acct__c=aid,Note__c='n'); insert new T7Zeta__c(Name='z',Up__c=pid); insert new T7Detail__c(Name='d',Master__c=pid); }
 static String show(String rel,List<SObject> ps){ List<SObject> cs=ps[0].getSObjects(rel); if(cs==null) return 'null'; SObject c=cs[0]; Map<String,Object> m=c.getPopulatedFieldsAsMap(); Map<String,Object> copy=new Map<String,Object>(); for(String k:m.keySet()) copy.put(k,'v'); return String.join(new List<String>(m.keySet()),',')+'/'+JSON.serialize(copy)+'/'+String.valueOf(c).replaceAll('=[^,}]*','='); }
 static User user(String n,String setName){ User u=new User(Alias='t7u',LastName=n,Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id,Username=n+'.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid'); insert u; insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:setName].Id); return u; }
 @IsTest static void run(){ String z='';
  Account a=new Account(Name='w'); insert a; List<Account> fifty=new List<Account>(); for(Integer i=0;i<50;i++) fifty.add(new Account(Name='f'+i)); Integer c0;
  c0=Limits.getCpuTime(); insert new List<Account>(); z+='emptyIns='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); insert new Account(Name='i'); z+='ins='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); update new Account(Id=a.Id,Name='u'); z+='upd='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); upsert new Account(Id=a.Id,Name='v'); z+='ups='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); Database.insert(new Account(Name='d'),false); z+='dbins='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); insert new T7Parent__c(Name='k'); z+='insCustom='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); insert fifty; z+='ins50='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); delete new Account(Id=a.Id); z+='del='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); undelete new Account(Id=a.Id); z+='undel='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); List<Account> got=[SELECT Id FROM Account LIMIT 1]; z+='soql='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime(); List<SObject> got2=Database.query('SELECT Id FROM Account LIMIT 1'); z+='soqlDyn='+(Limits.getCpuTime()-c0)+' ';
  c0=Limits.getCpuTime();  z+='none='+(Limits.getCpuTime()-c0)+' ';
 System.assert(false,z); }
}
