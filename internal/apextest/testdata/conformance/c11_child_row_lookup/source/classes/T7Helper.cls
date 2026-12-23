@IsTest private class T7Helper {
 static Id pid; static Id aid;
 static void seed(){ T7Parent__c p=new T7Parent__c(Name='p'); insert p; pid=p.Id; Account a=new Account(Name='a'); insert a; aid=a.Id; insert new Contact(LastName='c',AccountId=aid); insert new T7Alpha__c(Name='x',Parent__c=pid,Acct__c=aid,Note__c='n'); insert new T7Zeta__c(Name='z',Up__c=pid); insert new T7Detail__c(Name='d',Master__c=pid); }
 static String show(String rel,List<SObject> ps){ List<SObject> cs=ps[0].getSObjects(rel); if(cs==null) return 'null'; SObject c=cs[0]; Map<String,Object> m=c.getPopulatedFieldsAsMap(); Map<String,Object> copy=new Map<String,Object>(); for(String k:m.keySet()) copy.put(k,'v'); return String.join(new List<String>(m.keySet()),',')+'/'+JSON.serialize(copy)+'/'+String.valueOf(c).replaceAll('=[^,}]*','='); }
 static User user(String n,String setName){ User u=new User(Alias='t7u',LastName=n,Email='capture@example.invalid',EmailEncodingKey='UTF-8',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='GMT',ProfileId=[SELECT Id FROM Profile WHERE Name='Standard User'].Id,Username=n+'.'+UserInfo.getOrganizationId()+'.'+System.now().getTime()+'@example.invalid'); insert u; insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:setName].Id); return u; }
 @IsTest static void run(){ String z='';
  seed();
  z+='dyn='+show('Alphas__r',T7Prod.dyn('SELECT Id,(SELECT Id,Name FROM Alphas__r) FROM T7Parent__c WHERE Id=:pid',pid))+' | inl='+show('Alphas__r',T7Prod.inl(pid));
 System.assert(false,z); }
}
