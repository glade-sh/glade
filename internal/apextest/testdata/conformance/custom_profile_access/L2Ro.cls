@IsTest private class L2Ro {
 static String all(String l){ String r=l; for(String o:new List<String>{'Opportunity','Lead','Contact','Account','Case','PermAlpha__c'}){ Map<String,Schema.SObjectField> m=Schema.getGlobalDescribe().get(o).getDescribe().fields.getMap(); r+=' '+o+'='; for(String f:new List<String>{'rotxt__c','roflag__c','ronum__c','txt__c'}) if(m.containsKey(f)) r+=L2P.f(m.get(f).getDescribe())+','; } return r; }
 static String typed(String l){ return l+' typed '+L2P.f(Opportunity.RoTxt__c.getDescribe())+L2P.f(Contact.RoNum__c.getDescribe())+L2P.f(Lead.RoFlag__c.getDescribe()); }
 static void admin(String ps){ User me=[SELECT Id FROM User WHERE Id=:UserInfo.getUserId()]; List<String> r=new List<String>(); if(ps!=null) System.runAs(me){ insert new PermissionSetAssignment(AssigneeId=me.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name=:ps].Id); }
  r.add(all('before')); r.add(typed('before')); System.runAs(me){ r.add(all('inside')); r.add(typed('inside')); } r.add(all('after')); System.assert(false,'RO|'+ps+'\n'+String.join(r,'\n')); }
 @IsTest static void none(){ admin(null); }
 @IsTest static void ro(){ admin('RoSet'); }
 @IsTest static void rw(){ admin('RwSet'); }
 static String put(SObject x,String perm,Boolean ins){ x.put('Permissions'+perm,true); String last=''; for(Integer i=0;i<15;i++){ try { if(ins) insert x; else update x; return 'ok'; } catch(DmlException e){ last=e.getMessage(); if(!last.contains('depends on permission(s): ')) return last; String t=last.substringAfter('depends on permission(s): ').substringBefore(': '); if(t.contains('Read ')) return last; for(String n:t.split(',')) { try { x.put('Permissions'+n.trim(),true); } catch(Exception q){ return last+' / '+q.getMessage(); } } if(ins) x.Id=null; } } return last; }
 static String acc(){ return L2P.o(PermAlpha__c.SObjectType.getDescribe())+' '+L2P.o(Account.SObjectType.getDescribe())+' '+L2P.o(Lead.SObjectType.getDescribe())+' id='+L2P.f(PermAlpha__c.Id.getDescribe()); }
 static void change(String perm){ User u=L2P.actor('PermBare'); User me=new User(Id=UserInfo.getUserId()); PermissionSet x=new PermissionSet(Name='MadeLater',Label='MadeLater'); List<String> r=new List<String>(); System.runAs(me){ insert x; insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=x.Id); }
  System.runAs(u){ r.add('first '+acc()); } System.runAs(me){ r.add('update '+put(new PermissionSet(Id=x.Id),perm,false)); } System.runAs(u){ r.add('second '+acc()); }
  System.runAs(me){ try { update new PermissionSet(Id=x.Id,PermissionsViewAllData=false,PermissionsModifyAllData=false); r.add('back ok'); } catch(Exception e){ r.add('back '+e.getMessage()); } } System.runAs(u){ r.add('third '+acc()); }
  System.assert(false,'RO|change '+perm+'\n'+String.join(r,'\n')); }
 @IsTest static void changeModify(){ change('ModifyAllData'); }
 static void mute(String perm,Boolean muted){ User u=L2P.actor('PermBare'); User me=new User(Id=UserInfo.getUserId()); List<String> r=new List<String>(); System.runAs(me){ try { PermissionSet x=new PermissionSet(Name='MadeMember',Label='MadeMember'); r.add('set '+put(x,perm,true)); PermissionSetGroup g=new PermissionSetGroup(DeveloperName='MadeGroup',MasterLabel='MadeGroup'); insert g; insert new PermissionSetGroupComponent(PermissionSetGroupId=g.Id,PermissionSetId=x.Id);
   if(muted){ SObject m=Schema.getGlobalDescribe().get('MutingPermissionSet').newSObject(); m.put('DeveloperName','MadeMute'); m.put('MasterLabel','MadeMute'); r.add('mute '+put(m,perm,true)); insert new PermissionSetGroupComponent(PermissionSetGroupId=g.Id,PermissionSetId=m.Id); }
   Test.calculatePermissionSetGroup(g.Id); r.add('status '+[SELECT Status FROM PermissionSetGroup WHERE Id=:g.Id].Status); insert new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetGroupId=g.Id); } catch(Exception e){ r.add('setup '+e.getMessage()); } }
  System.runAs(u){ r.add('as '+acc()); } System.assert(false,'RO|mute '+perm+' '+muted+'\n'+String.join(r,'\n')); }
 @IsTest static void groupModify(){ mute('ModifyAllData',false); }
 @IsTest static void mutedModify(){ mute('ModifyAllData',true); }
}
