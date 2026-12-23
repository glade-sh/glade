@IsTest private class T7AdminDef1 {
 static Id pid; static Id aid;
 static void seed(){ T7Parent__c p=new T7Parent__c(Name='p'); insert p; pid=p.Id; Account a=new Account(Name='a'); insert a; aid=a.Id; insert new Contact(LastName='c',AccountId=aid); insert new T7Alpha__c(Name='x',Parent__c=pid,Acct__c=aid,Note__c='n'); insert new T7Zeta__c(Name='z',Up__c=pid); insert new T7Detail__c(Name='d',Master__c=pid); }
 static String show(String rel,List<SObject> ps){ List<SObject> cs=ps[0].getSObjects(rel); if(cs==null) return 'null'; SObject c=cs[0]; Map<String,Object> m=c.getPopulatedFieldsAsMap(); Map<String,Object> copy=new Map<String,Object>(); for(String k:m.keySet()) copy.put(k,'v'); return String.join(new List<String>(m.keySet()),',')+'/'+JSON.serialize(copy)+'/'+String.valueOf(c).replaceAll('=[^,}]*','='); }
 static User user(String n,String setName){ User u=new User(Alias='t7u',LastName=n,Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id,Username=n+'.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid'); insert u; insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:setName].Id); return u; }
 @IsTest static void run(){ String z='';
  seed();
  try{ z+='dyn.where='+show('Alphas__r',Database.query('SELECT Id,(SELECT Id,Name FROM Alphas__r WHERE Name!=\'zz\') FROM T7Parent__c WHERE Id=:pid '))+' | '; }catch(Exception e){ z+='dyn.where='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='dyn.other='+show('Zetas__r',Database.query('SELECT Id,(SELECT Id,Name FROM Zetas__r ) FROM T7Parent__c WHERE Id=:pid '))+' | '; }catch(Exception e){ z+='dyn.other='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='dyn.detail='+show('Details__r',Database.query('SELECT Id,(SELECT Id,Name FROM Details__r ) FROM T7Parent__c WHERE Id=:pid '))+' | '; }catch(Exception e){ z+='dyn.detail='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='dyn.parentpath='+show('Alphas__r',Database.query('SELECT Id,(SELECT Id,Parent__r.Name FROM Alphas__r ) FROM T7Parent__c WHERE Id=:pid '))+' | '; }catch(Exception e){ z+='dyn.parentpath='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='dyn.acctcustom='+show('T7Alphas__r',Database.query('SELECT Id,(SELECT Id,Name FROM T7Alphas__r ) FROM Account WHERE Id=:aid '))+' | '; }catch(Exception e){ z+='dyn.acctcustom='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='dyn.contact='+show('Contacts',Database.query('SELECT Id,(SELECT Id,LastName FROM Contacts ) FROM Account WHERE Id=:aid '))+' | '; }catch(Exception e){ z+='dyn.contact='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='inl.where='+show('Alphas__r',[SELECT Id,(SELECT Id,Name FROM Alphas__r WHERE Name!='zz') FROM T7Parent__c WHERE Id=:pid ])+' | '; }catch(Exception e){ z+='inl.where='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='inl.other='+show('Zetas__r',[SELECT Id,(SELECT Id,Name FROM Zetas__r ) FROM T7Parent__c WHERE Id=:pid ])+' | '; }catch(Exception e){ z+='inl.other='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='inl.detail='+show('Details__r',[SELECT Id,(SELECT Id,Name FROM Details__r ) FROM T7Parent__c WHERE Id=:pid ])+' | '; }catch(Exception e){ z+='inl.detail='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='inl.parentpath='+show('Alphas__r',[SELECT Id,(SELECT Id,Parent__r.Name FROM Alphas__r ) FROM T7Parent__c WHERE Id=:pid ])+' | '; }catch(Exception e){ z+='inl.parentpath='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='inl.acctcustom='+show('T7Alphas__r',[SELECT Id,(SELECT Id,Name FROM T7Alphas__r ) FROM Account WHERE Id=:aid ])+' | '; }catch(Exception e){ z+='inl.acctcustom='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
  try{ z+='inl.contact='+show('Contacts',[SELECT Id,(SELECT Id,LastName FROM Contacts ) FROM Account WHERE Id=:aid ])+' | '; }catch(Exception e){ z+='inl.contact='+e.getTypeName()+':'+e.getMessage().left(70)+' | '; }
 System.assert(false,z); }
}
