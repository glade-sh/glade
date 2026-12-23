@IsTest public without sharing class GpnPfUtil {
 static Integer n=0;
 public static List<String> CORE=new List<String>{'account','campaign','case','contact','lead','opportunity','pricebook2','product2'};
 public static List<String> MORE=new List<String>{'asset','campaignmember','contract','document','event','idea','individual','opportunitylineitem','order','orderitem','pricebookentry','quicktext','servicecontract','solution','task','user','gpnobj__c','gpnsetl__c','gpnseth__c','gpnconf__mdt'};
 // the prefix of the namespace, lower case, empty without one
 public static String ns(){ return GpnObj__c.SObjectType.getDescribe().getName().toLowerCase().substringBefore('gpnobj__c'); }
 public static String b(Boolean v){ return v?'1':'0'; }
 static User make(String p,Boolean mk){ n++; List<Profile> f=[SELECT Id FROM Profile WHERE Name=:p LIMIT 1]; if(f.isEmpty()) return null; User u=new User(Alias='pf'+n,Email='pf@example.invalid',EmailEncodingKey='UTF-8',LastName='Pf',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='pf-'+n+'-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=f[0].Id); if(mk) u.UserPermissionsMarketingUser=true; return u; }
 public static User actor(String p,Boolean mk){
  User u=make(p,mk); if(u==null) throw new PfException('noprofile');
  User me=new User(Id=UserInfo.getUserId());
  String first;
  System.runAs(me){ try{ Database.insert(u,AccessLevel.SYSTEM_MODE); }catch(DmlException e){ first=e.getMessage(); } }
  if(first==null) return u;
  User o=make('System Administrator',false);
  System.runAs(me){ UserRole r=new UserRole(Name='Pf'); Database.insert(r,AccessLevel.SYSTEM_MODE); o.UserRoleId=r.Id; Database.insert(o,AccessLevel.SYSTEM_MODE); }
  Contact c;
  System.runAs(o){ Account a=new Account(Name='PfPortal'); Database.insert(a,AccessLevel.SYSTEM_MODE); c=new Contact(LastName='PfPortal',AccountId=a.Id); Database.insert(c,AccessLevel.SYSTEM_MODE); }
  u=make(p,mk); u.ContactId=c.Id;
  System.runAs(me){ try{ Database.insert(u,AccessLevel.SYSTEM_MODE); first=null; }catch(DmlException e){ first+=' // '+e.getMessage(); } }
  if(first!=null) throw new PfException(first.left(400));
  return u; }
 public class PfException extends Exception{}
 public static String o(Schema.DescribeSObjectResult d){ return b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable())+b(d.isQueryable())+b(d.isUndeletable()); }
 public static String f(Schema.DescribeFieldResult d){ return b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable()); }
 public static String objects(String p,Boolean mk){ User u; try{ u=actor(p,mk); }catch(Exception e){ return 'NOUSER '+e.getTypeName()+' '+e.getMessage(); }
  List<String> r=new List<String>(); System.runAs(u){ Map<String,Schema.SObjectType> g=Schema.getGlobalDescribe(); for(List<String> l:new List<List<String>>{CORE,MORE}) for(String k:l) { String x=g.containsKey(k)?k:ns()+k; r.add(k+'='+(g.containsKey(x)?o(g.get(x).getDescribe()):'-')); } } return String.join(r,','); }
 public static Map<String,String> fields(User u,String k){ Map<String,String> r=new Map<String,String>(); System.runAs(u){ Map<String,Schema.SObjectField> m=Schema.getGlobalDescribe().get(k).getDescribe().fields.getMap(); for(String s:m.keySet()) r.put(s,f(m.get(s).getDescribe())); } return r; }
 public static SObject rec(String k){ Schema.SObjectType t=Schema.getGlobalDescribe().get(k); SObject s=t.newSObject();
  if(k=='case') s.put('Subject','pf'); else if(k=='contact') s.put('LastName','pf'); else if(k=='lead'){ s.put('LastName','pf'); s.put('Company','pf'); } else s.put('Name','pf');
  if(k=='opportunity'){ s.put('StageName','Prospecting'); s.put('CloseDate',Date.newInstance(2030,1,1)); } return s; }
 static List<String> seen=new List<String>();
 static String code(Exception e){ String m=e.getTypeName()+' '+e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}(?=[;, ])','ID').left(150); Integer i=seen.indexOf(m); if(i<0){ i=seen.size(); seen.add(m); } return String.fromCharArray(new List<Integer>{97+i}); }
 static SObject admin(String k,Id owner){ SObject s; if(k!='product2'&&k!='pricebook2'){ s=rec(k); s.put('OwnerId',owner); try{ Database.insert(s,AccessLevel.SYSTEM_MODE); return s; }catch(DmlException e){} } s=rec(k); Database.insert(s,AccessLevel.SYSTEM_MODE); return s; }
 static String upd(String k){ return k=='case'?'Subject':(k=='contact'||k=='lead'?'LastName':'Name'); }
 // insert, insert user mode, update, update user mode, delete, delete user mode, query, query user mode
 public static String dml(String p,Boolean mk){ User u; try{ u=actor(p,mk); }catch(Exception e){ return 'NOUSER'; }
  Map<String,List<SObject>> have=new Map<String,List<SObject>>(); for(String k:CORE) have.put(k,new List<SObject>{admin(k,u.Id),admin(k,u.Id)});
  List<String> r=new List<String>(); System.runAs(u){ for(String k:CORE){ String s=''; List<SObject> h=have.get(k);
   try{ insert rec(k); s+='.'; }catch(Exception e){ s+=code(e); }
   try{ Database.insert(rec(k),AccessLevel.USER_MODE); s+='.'; }catch(Exception e){ s+=code(e); }
   try{ SObject x=h[0].getSObjectType().newSObject(h[0].Id); x.put(upd(k),'pf2'); update x; s+='.'; }catch(Exception e){ s+=code(e); }
   try{ SObject x=h[0].getSObjectType().newSObject(h[0].Id); x.put(upd(k),'pf3'); Database.update(x,AccessLevel.USER_MODE); s+='.'; }catch(Exception e){ s+=code(e); }
   try{ List<SObject> x=Database.query('SELECT Id FROM '+k+' LIMIT 1'); s+='.'; }catch(Exception e){ s+=code(e); }
   try{ List<SObject> x=Database.query('SELECT Id,'+upd(k)+' FROM '+k+' WITH USER_MODE LIMIT 1'); s+='.'; }catch(Exception e){ s+=code(e); }
   try{ delete h[0].getSObjectType().newSObject(h[0].Id); s+='.'; }catch(Exception e){ s+=code(e); }
   try{ Database.delete(h[1].getSObjectType().newSObject(h[1].Id),AccessLevel.USER_MODE); s+='.'; }catch(Exception e){ s+=code(e); }
   r.add(k+'='+s); } }
  String z=String.join(r,','); for(Integer i=0;i<seen.size();i++) z+='\n'+String.fromCharArray(new List<Integer>{97+i})+' '+seen[i]; return z; }
}
