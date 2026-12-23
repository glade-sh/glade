@IsTest private class GpnPfField {
 static String b(Boolean v){ return v?'1':'0'; }
 static String err(Exception e){ return e.getTypeName()+' '+e.getMessage().replaceAll('[a-zA-Z0-9]{15,18}(?=[;, ])','ID').left(110); }
 static void go(String p,Boolean granted){ User me=new User(Id=UserInfo.getUserId()); User u=new User(Alias='pff',Email='pf@example.invalid',EmailEncodingKey='UTF-8',LastName='Pf',LanguageLocaleKey='en_US',LocaleSidKey='en_US',TimeZoneSidKey='America/Los_Angeles',Username='pff-'+UserInfo.getOrganizationId()+'@example.invalid',ProfileId=[SELECT Id FROM Profile WHERE Name=:p].Id); System.runAs(me){ Database.insert(u,AccessLevel.SYSTEM_MODE); if(granted) Database.insert(new PermissionSetAssignment(AssigneeId=u.Id,PermissionSetId=[SELECT Id FROM PermissionSet WHERE Name='GpnPfFields'].Id),AccessLevel.SYSTEM_MODE); }
  List<String> r=new List<String>(); System.runAs(u){ for(String o:new List<String>{'Account','Campaign','Case','Product2'}){ Schema.DescribeFieldResult d=Schema.getGlobalDescribe().get(o).getDescribe().fields.getMap().get(GpnPfUtil.ns()+'gpnpftxt__c').getDescribe(); String s=o.toLowerCase()+'.describe:'+b(d.isAccessible())+b(d.isCreateable())+b(d.isUpdateable());
   try{ s+='\n'+o.toLowerCase()+'.query:'; s+=Database.query('SELECT GpnPfTxt__c FROM '+o).size(); }catch(Exception e){ s+=err(e); } try{ s+='\n'+o.toLowerCase()+'.userMode:'; s+=Database.query('SELECT GpnPfTxt__c FROM '+o+' WITH USER_MODE').size(); }catch(Exception e){ s+=err(e); } r.add(s); } 
   try{ Database.insert(new Account(Name='a',GpnPfTxt__c='x'),AccessLevel.USER_MODE); r.add('account.insertUser:ok'); }catch(Exception e){ r.add('account.insertUser:'+err(e)); } }
  System.assert(false,'CF|'+p+(granted?' +set':'')+'\n'+String.join(r,'\n')); }
 @IsTest static void n0() { go('Standard User',false); }
 @IsTest static void g0() { go('Standard User',true); }
 @IsTest static void n1() { go('Marketing User',false); }
 @IsTest static void g1() { go('Marketing User',true); }
 @IsTest static void n2() { go('Contract Manager',false); }
 @IsTest static void g2() { go('Contract Manager',true); }
 @IsTest static void n3() { go('Solution Manager',false); }
 @IsTest static void g3() { go('Solution Manager',true); }
 @IsTest static void n4() { go('Standard Platform User',false); }
}
