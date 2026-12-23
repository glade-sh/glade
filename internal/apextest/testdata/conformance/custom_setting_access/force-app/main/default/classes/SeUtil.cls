@IsTest public without sharing class SeUtil {
 static Integer n=0;
 static String b(Boolean v){ return v?'1':'0'; }
 public static User actor(String p,String ps){ n++; User me=new User(Id=UserInfo.getUserId()); User u=new User(Alias='se'+n,Email='se@example.invalid',EmailEncodingKey='UTF-8',LastName='Se',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='se-'+n+'-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p LIMIT 1].Id);
  System.runAs(me){ Database.insert(u,AccessLevel.SYSTEM_MODE); if(ps!=null) Database.insert(new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:ps LIMIT 1].Id),AccessLevel.SYSTEM_MODE); } return u; }
 static String dsc(Schema.SObjectType t,List<String> fs){ Schema.DescribeSObjectResult d=t.getDescribe(); String s=b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable())+b(d.isQueryable())+b(d.isUndeletable()); Map<String,Schema.SObjectField> m=d.fields.getMap(); for(String f:fs) if(m.containsKey(f)){ Schema.DescribeFieldResult x=m.get(f).getDescribe(); s+=' '+f+'='+b(x.isAccessible())+b(x.isCreateable())+b(x.isUpdateable()); } return s; }
 static String err(Exception e){ return e.getTypeName()+' '+e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}(?=[;, ])','ID').left(130); }
 static String q(String s){ try{ return String.valueOf(Database.query(s).size()); }catch(Exception e){ return err(e); } }
 static SObject rec(Boolean h,String k){ if(h) return new SetH__c(SetupOwnerId=UserInfo.getUserId(),On__c=true,Txt__c=k); return new SetL__c(Name=k,On__c=true,Txt__c=k); }
 static String ins(Boolean h,String k,AccessLevel m){ Savepoint sp=Database.setSavepoint(); String r; try{ if(m==null) insert rec(h,k); else Database.insert(rec(h,k),m); r='ok'; }catch(Exception e){ r=err(e); } Database.rollback(sp); return r; }
 static String upd(SObject s,AccessLevel m){ try{ SObject x=s.getSObjectType().newSObject(s.Id); x.put('Txt__c','z'); if(m==null) update x; else Database.update(x,m); return 'ok'; }catch(Exception e){ return err(e); } }
 static String del(SObject s,AccessLevel m){ Savepoint sp=Database.setSavepoint(); String r; try{ SObject x=s.getSObjectType().newSObject(s.Id); if(m==null) delete x; else Database.delete(x,m); r='ok'; }catch(Exception e){ r=err(e); } Database.rollback(sp); return r; }
 static String strip(AccessType a,SObject s){ try{ return String.valueOf(Security.stripInaccessible(a,new List<SObject>{s}).getRemovedFields()); }catch(Exception e){ return err(e); } }
 public static String setting(String p,String ps,Boolean h){ String o=h?'SetH__c':'SetL__c'; SObject own=h?(SObject)new SetH__c(SetupOwnerId=UserInfo.getOrganizationId(),On__c=true,Txt__c='o'):(SObject)new SetL__c(Name='o',On__c=true,Txt__c='o'); User u=actor(p,ps); Database.insert(own,AccessLevel.SYSTEM_MODE); List<String> r=new List<String>();
  System.runAs(u){ r.add('describe:'+dsc(own.getSObjectType(),new List<String>{'id','name','setupownerid','on__c','txt__c'}));
   if(h){ try{ List<SetH__c> x=[SELECT On__c FROM SetH__c]; r.add('static:'+x.size()); }catch(Exception e){ r.add('static:'+err(e)); } } else { try{ List<SetL__c> x=[SELECT On__c FROM SetL__c]; r.add('static:'+x.size()); }catch(Exception e){ r.add('static:'+err(e)); } }
   r.add('query:'+q('SELECT Id,On__c FROM '+o)); r.add('userMode:'+q('SELECT Id,On__c FROM '+o+' WITH USER_MODE')); r.add('idUserMode:'+q('SELECT Id FROM '+o+' WITH USER_MODE')); r.add('systemMode:'+q('SELECT Id,On__c FROM '+o+' WITH SYSTEM_MODE')); r.add('enforced:'+q('SELECT Id,On__c FROM '+o+' WITH SECURITY_ENFORCED'));
   try{ r.add('get:'+(h?SetH__c.getInstance().On__c+'/'+SetH__c.getOrgDefaults().On__c:SetL__c.getInstance('o').On__c+'/'+SetL__c.getAll().size())); }catch(Exception e){ r.add('get:'+err(e)); }
   r.add('insert:'+ins(h,'a',null)); r.add('insertUser:'+ins(h,'b',AccessLevel.USER_MODE)); r.add('insertSystem:'+ins(h,'c',AccessLevel.SYSTEM_MODE)); r.add('update:'+upd(own,null)); r.add('updateUser:'+upd(own,AccessLevel.USER_MODE)); r.add('delete:'+del(own,null)); r.add('deleteUser:'+del(own,AccessLevel.USER_MODE));
   r.add('stripRead:'+strip(AccessType.READABLE,own)); r.add('stripCreate:'+strip(AccessType.CREATABLE,rec(h,'d')));
  } return 'SET|'+p+'+'+ps+'|'+o+'\n'+String.join(r,'\n'); }
 public static String mdt(String p,String ps){ User u=actor(p,ps); List<String> r=new List<String>(); System.runAs(u){ r.add('describe:'+dsc(Conf__mdt.SObjectType,new List<String>{'id','developername','masterlabel','namespaceprefix','val__c','flag__c'}));
   try{ List<Conf__mdt> x=[SELECT DeveloperName,Val__c FROM Conf__mdt]; r.add('static:'+x.size()+x[0].Val__c); }catch(Exception e){ r.add('static:'+err(e)); }
   r.add('query:'+q('SELECT DeveloperName,Val__c FROM Conf__mdt')); r.add('userMode:'+q('SELECT DeveloperName,Val__c FROM Conf__mdt WITH USER_MODE')); r.add('idUserMode:'+q('SELECT Id FROM Conf__mdt WITH USER_MODE')); r.add('systemMode:'+q('SELECT DeveloperName,Val__c FROM Conf__mdt WITH SYSTEM_MODE')); r.add('enforced:'+q('SELECT DeveloperName,Val__c FROM Conf__mdt WITH SECURITY_ENFORCED'));
   try{ r.add('get:'+Conf__mdt.getInstance('One')?.Val__c+'/'+Conf__mdt.getAll().size()); }catch(Exception e){ r.add('get:'+err(e)); }
   r.add('stripRead:'+strip(AccessType.READABLE,new Conf__mdt(DeveloperName='x',Val__c='y')));
  } return 'MDT|'+p+'+'+ps+'\n'+String.join(r,'\n'); }
}
