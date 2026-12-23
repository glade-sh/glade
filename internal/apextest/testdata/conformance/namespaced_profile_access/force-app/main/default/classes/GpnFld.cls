@IsTest private class GpnFld {
 static String b(Boolean v){ return v?'1':'0'; }
 static String err(Exception e){ return e.getTypeName()+' '+e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}(?=[;, ])','ID').left(150); }
 static String q(String s){ try{ return String.valueOf(Database.query(s).size()); }catch(Exception e){ return err(e); } }
 static String key(String o){ return (o=='Account'?'':GpnPfUtil.ns())+o.toLowerCase(); }
 static String run(){ List<String> r=new List<String>(); for(String o:new List<String>{'Account','GpnObj__c'}){ String l=o.toLowerCase()+'.'; Schema.DescribeSObjectResult d=Schema.getGlobalDescribe().get(key(o)).getDescribe(); r.add(l+'object:'+b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable())+b(d.isDeletable())); Schema.DescribeFieldResult f=d.fields.getMap().get(GpnPfUtil.ns()+'gpnpftxt__c').getDescribe(); r.add(l+'describe:'+b(f.isAccessible())+b(f.isCreateable())+b(f.isUpdateable()));
   String s='SELECT GpnPfTxt__c FROM '+o; r.add(l+'query:'+q(s)); r.add(l+'userMode:'+q(s+' WITH USER_MODE')); r.add(l+'enforced:'+q(s+' WITH SECURITY_ENFORCED')); r.add(l+'systemMode:'+q(s+' WITH SYSTEM_MODE')); r.add(l+'idUserMode:'+q('SELECT Id FROM '+o+' WITH USER_MODE'));
   for(Integer i=0;i<3;i++){ SObject x=Schema.getGlobalDescribe().get(key(o)).newSObject(); x.put('Name','a'); x.put('GpnPfTxt__c','x'); String z=l+(i==0?'insert:':(i==1?'insertUser:':'insertSystem:')); try{ if(i==0) insert x; else Database.insert(x,i==1?AccessLevel.USER_MODE:AccessLevel.SYSTEM_MODE); r.add(z+'ok'); }catch(Exception e){ r.add(z+err(e)); } } }
  try{ r.add('account.static:'+[SELECT GpnPfTxt__c FROM Account].size()); }catch(Exception e){ r.add('account.static:'+err(e)); }
  try{ r.add('gpnobj__c.static:'+[SELECT GpnPfTxt__c FROM GpnObj__c].size()); }catch(Exception e){ r.add('gpnobj__c.static:'+err(e)); } return String.join(r,'\n'); }
 static void go(String p,Boolean set1){ User u=GpnPfUtil.actor(p,false); if(set1) System.runAs(new User(Id=UserInfo.getUserId())){ Database.insert(new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='GpnObjOnly'].Id),AccessLevel.SYSTEM_MODE); } String s; System.runAs(u){ s=run(); } System.assert(false,'FLD|'+p+(set1?' +obj':'')+'\n'+s); }
 // map keys with and without the namespace prefix
 @IsTest static void keys() { String n=GpnPfUtil.ns(); Map<String,Schema.SObjectType> g=Schema.getGlobalDescribe(); Map<String,Schema.SObjectField> f=Account.SObjectType.getDescribe().fields.getMap(); System.assert(false,'KEYS|prefix '+b(n!='')+'\nglobal.plain:'+b(g.containsKey('gpnobj__c'))+b(g.get('gpnobj__c')!=null)+'\nglobal.prefixed:'+b(g.containsKey(n+'gpnobj__c'))+b(g.get(n+'gpnobj__c')!=null)+'\nfields.plain:'+b(f.containsKey('gpnpftxt__c'))+b(f.get('gpnpftxt__c')!=null)+'\nfields.prefixed:'+b(f.containsKey(n+'gpnpftxt__c'))+b(f.get(n+'gpnpftxt__c')!=null)); }
 @IsTest static void self() { String s=run(); System.assert(false,'FLD|self\n'+s); }
 @IsTest static void f0() { go('System Administrator',false); }
 @IsTest static void o0() { go('System Administrator',true); }
 @IsTest static void f1() { go('Standard User',false); }
 @IsTest static void o1() { go('Standard User',true); }
 @IsTest static void f2() { go('Marketing User',false); }
 @IsTest static void o2() { go('Marketing User',true); }
 @IsTest static void f3() { go('Contract Manager',false); }
 @IsTest static void o3() { go('Contract Manager',true); }
 @IsTest static void f4() { go('Solution Manager',false); }
 @IsTest static void o4() { go('Solution Manager',true); }
 @IsTest static void f5() { go('Standard Platform User',false); }
 @IsTest static void o5() { go('Standard Platform User',true); }
}
